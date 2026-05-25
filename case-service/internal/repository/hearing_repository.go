package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"case-service/internal/db"
	"case-service/internal/model"
)

type HearingRepository interface {
	Create(ctx context.Context, h *model.Hearing) error
	FindByID(ctx context.Context, id string) (*model.Hearing, error)
	ListByCaseID(ctx context.Context, caseID string) ([]*model.Hearing, error)
	List(ctx context.Context, f *model.HearingFilter) ([]*model.Hearing, int, error)
	Update(ctx context.Context, h *model.Hearing) error
	Delete(ctx context.Context, id string) error
	FindEarliestUpcoming(ctx context.Context, caseID string) (*model.Hearing, error)
}

type hearingRepository struct{ q db.Querier }

func NewHearingRepository(q db.Querier) HearingRepository { return &hearingRepository{q: q} }

const hearingColumns = `
	id, case_id, chamber_id, title, scheduled_at,
	court, room, type, purpose, status, notes,
	created_by, created_at, updated_at`

func (r *hearingRepository) Create(ctx context.Context, h *model.Hearing) error {
	const q = `
		INSERT INTO hearings
			(id, case_id, chamber_id, title, scheduled_at,
			 court, room, type, purpose, status, notes,
			 created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`
	_, err := r.q.ExecContext(ctx, q,
		h.ID, h.CaseID, h.ChamberID, h.Title, h.ScheduledAt,
		h.Court, h.Room, h.Type, h.Purpose, h.Status, h.Notes,
		h.CreatedBy, h.CreatedAt, h.UpdatedAt,
	)
	return err
}

func (r *hearingRepository) FindByID(ctx context.Context, id string) (*model.Hearing, error) {
	q := fmt.Sprintf(`SELECT %s FROM hearings WHERE id = $1`, hearingColumns)
	h := &model.Hearing{}
	err := r.q.QueryRowContext(ctx, q, id).Scan(
		&h.ID, &h.CaseID, &h.ChamberID, &h.Title, &h.ScheduledAt,
		&h.Court, &h.Room, &h.Type, &h.Purpose, &h.Status, &h.Notes,
		&h.CreatedBy, &h.CreatedAt, &h.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return h, nil
}

func (r *hearingRepository) ListByCaseID(ctx context.Context, caseID string) ([]*model.Hearing, error) {
	q := fmt.Sprintf(`SELECT %s FROM hearings WHERE case_id = $1 ORDER BY scheduled_at ASC`, hearingColumns)
	rows, err := r.q.QueryContext(ctx, q, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanHearings(rows)
}

func (r *hearingRepository) List(ctx context.Context, f *model.HearingFilter) ([]*model.Hearing, int, error) {
	qb := &queryBuilder{}

	if f.ChamberID != "" {
		qb.Add("chamber_id = ?", f.ChamberID)
	}
	if f.CaseID != "" {
		qb.Add("case_id = ?", f.CaseID)
	}
	if f.Status != "" {
		qb.Add("status = ?", f.Status)
	}
	if f.Court != "" {
		qb.Add("court ILIKE ?", "%"+f.Court+"%")
	}
	if f.Upcoming {
		qb.Add("scheduled_at > ?", time.Now().UTC())
		qb.Add("status = ?", string(model.HearingStatusScheduled))
	}
	if f.DateFrom != "" {
		qb.Add("scheduled_at >= ?", f.DateFrom)
	}
	if f.DateTo != "" {
		qb.Add("scheduled_at < ?", f.DateTo+" 23:59:59")
	}

	var total int
	countQ := fmt.Sprintf("SELECT COUNT(*) FROM hearings %s", qb.Where())
	if err := r.q.QueryRowContext(ctx, countQ, qb.Args()...).Scan(&total); err != nil {
		return nil, 0, err
	}

	selectQ := fmt.Sprintf(
		`SELECT %s FROM hearings %s ORDER BY scheduled_at ASC LIMIT $%d OFFSET $%d`,
		hearingColumns, qb.Where(), qb.NextIdx(), qb.NextIdx()+1,
	)
	rows, err := r.q.QueryContext(ctx, selectQ, qb.AppendArgs(f.Limit, f.Offset())...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	hearings, err := scanHearings(rows)
	return hearings, total, err
}

func (r *hearingRepository) Update(ctx context.Context, h *model.Hearing) error {
	h.UpdatedAt = time.Now().UTC()
	const q = `
		UPDATE hearings
		SET title=$2, scheduled_at=$3, court=$4, room=$5,
		    type=$6, purpose=$7, status=$8, notes=$9, updated_at=$10
		WHERE id=$1`
	res, err := r.q.ExecContext(ctx, q,
		h.ID, h.Title, h.ScheduledAt, h.Court, h.Room,
		h.Type, h.Purpose, h.Status, h.Notes, h.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *hearingRepository) Delete(ctx context.Context, id string) error {
	res, err := r.q.ExecContext(ctx, `DELETE FROM hearings WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *hearingRepository) FindEarliestUpcoming(ctx context.Context, caseID string) (*model.Hearing, error) {
	q := fmt.Sprintf(`
		SELECT %s FROM hearings
		WHERE case_id = $1
		  AND scheduled_at > NOW()
		  AND status = 'scheduled'
		ORDER BY scheduled_at ASC
		LIMIT 1`, hearingColumns)

	h := &model.Hearing{}
	err := r.q.QueryRowContext(ctx, q, caseID).Scan(
		&h.ID, &h.CaseID, &h.ChamberID, &h.Title, &h.ScheduledAt,
		&h.Court, &h.Room, &h.Type, &h.Purpose, &h.Status, &h.Notes,
		&h.CreatedBy, &h.CreatedAt, &h.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return h, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func scanHearing(s rowScanner, h *model.Hearing) error {
	return s.Scan(
		&h.ID, &h.CaseID, &h.ChamberID, &h.Title, &h.ScheduledAt,
		&h.Court, &h.Room, &h.Type, &h.Purpose, &h.Status, &h.Notes,
		&h.CreatedBy, &h.CreatedAt, &h.UpdatedAt,
	)
}

func scanHearings(rows *sql.Rows) ([]*model.Hearing, error) {
	var out []*model.Hearing
	for rows.Next() {
		h := &model.Hearing{}
		if err := scanHearing(rows, h); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
