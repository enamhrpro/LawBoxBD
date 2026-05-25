package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"audit-service/internal/model"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) LogAudit(ctx context.Context, req *model.LogAuditRequest) (*model.AuditEntry, error) {
	id := uuid.New().String()

	// Compute chain hash for tamper-evidence
	prevHash := r.getLastHash(ctx)
	hashInput := fmt.Sprintf("%s|%v|%s|%v|%s|%s",
		id, req.ActorID, req.Action, req.ResourceID, req.Service, time.Now().UTC().Format(time.RFC3339Nano))
	if prevHash != nil {
		hashInput += "|" + *prevHash
	}
	rowHash := hashString(hashInput)

	oldJSON := marshalJSON(req.OldValues)
	newJSON := marshalJSON(req.NewValues)
	metaJSON := marshalJSON(req.Metadata)

	entry := &model.AuditEntry{
		ID:           id,
		ActorID:      req.ActorID,
		ActorEmail:   req.ActorEmail,
		ActorRole:    req.ActorRole,
		ActorIP:      req.ActorIP,
		ChamberID:    req.ChamberID,
		Action:       req.Action,
		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,
		RequestID:    req.RequestID,
		Service:      req.Service,
		Method:       req.Method,
		Path:         req.Path,
		Status:       req.Status,
		StatusCode:   req.StatusCode,
		PrevHash:     prevHash,
		RowHash:      &rowHash,
		CreatedAt:    time.Now(),
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO audit_log
			(id, actor_id, actor_email, actor_role, actor_ip, chamber_id,
			 action, resource_type, resource_id, request_id, service, method, path,
			 status, status_code, old_values, new_values, metadata, prev_hash, row_hash, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)`,
		entry.ID, entry.ActorID, entry.ActorEmail, entry.ActorRole, entry.ActorIP, entry.ChamberID,
		entry.Action, entry.ResourceType, entry.ResourceID, entry.RequestID,
		entry.Service, entry.Method, entry.Path,
		entry.Status, entry.StatusCode, oldJSON, newJSON, metaJSON,
		entry.PrevHash, entry.RowHash, entry.CreatedAt,
	)
	return entry, err
}

func (r *Repository) QueryAudit(ctx context.Context, req *model.AuditQueryRequest) ([]*model.AuditEntry, int, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 500 {
		req.PageSize = 50
	}

	where := []string{"1=1"}
	args := []interface{}{}
	n := 1

	addFilter := func(col string, val *string) {
		if val != nil {
			where = append(where, fmt.Sprintf("%s = $%d", col, n))
			args = append(args, *val)
			n++
		}
	}

	addFilter("chamber_id",    req.ChamberID)
	addFilter("actor_id",      req.ActorID)
	addFilter("action",        req.Action)
	addFilter("resource_type", req.ResourceType)
	addFilter("resource_id",   req.ResourceID)
	addFilter("service",       req.Service)
	addFilter("status",        req.Status)

	if req.DateFrom != nil {
		where = append(where, fmt.Sprintf("created_at >= $%d", n))
		args = append(args, *req.DateFrom)
		n++
	}
	if req.DateTo != nil {
		where = append(where, fmt.Sprintf("created_at <= $%d", n))
		args = append(args, *req.DateTo)
		n++
	}

	clause := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM audit_log WHERE "+clause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.PageSize
	args = append(args, req.PageSize, offset)

	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, actor_id, actor_email, actor_role, actor_ip, chamber_id,
		       action, resource_type, resource_id, service, method, path,
		       status, status_code, row_hash, created_at
		FROM audit_log WHERE %s
		ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, clause, n, n+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var entries []*model.AuditEntry
	for rows.Next() {
		e := &model.AuditEntry{}
		if err := rows.Scan(
			&e.ID, &e.ActorID, &e.ActorEmail, &e.ActorRole, &e.ActorIP, &e.ChamberID,
			&e.Action, &e.ResourceType, &e.ResourceID, &e.Service, &e.Method, &e.Path,
			&e.Status, &e.StatusCode, &e.RowHash, &e.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		entries = append(entries, e)
	}
	return entries, total, nil
}

func (r *Repository) LogSecurityEvent(ctx context.Context, req *model.LogSecurityEventRequest) (*model.SecurityEvent, error) {
	id := uuid.New().String()
	ctxJSON := marshalJSON(req.Context)
	ev := &model.SecurityEvent{
		ID:          id,
		AuditLogID:  req.AuditLogID,
		EventClass:  req.EventClass,
		Severity:    req.Severity,
		ActorID:     req.ActorID,
		ActorIP:     req.ActorIP,
		ChamberID:   req.ChamberID,
		Description: req.Description,
		CreatedAt:   time.Now(),
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO security_events (id, audit_log_id, event_class, severity, actor_id, actor_ip, chamber_id, description, context, is_resolved, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,false,$10)`,
		ev.ID, ev.AuditLogID, ev.EventClass, ev.Severity, ev.ActorID, ev.ActorIP,
		ev.ChamberID, ev.Description, ctxJSON, ev.CreatedAt,
	)
	return ev, err
}

func (r *Repository) getLastHash(ctx context.Context) *string {
	var h string
	err := r.db.QueryRowContext(ctx, `SELECT row_hash FROM audit_log ORDER BY created_at DESC LIMIT 1`).Scan(&h)
	if err != nil {
		return nil
	}
	return &h
}

func hashString(s string) string {
	h := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", h)
}

func marshalJSON(v interface{}) *string {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	s := string(b)
	return &s
}
