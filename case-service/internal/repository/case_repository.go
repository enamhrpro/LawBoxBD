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

type CaseRepository interface {
	Create(ctx context.Context, c *model.Case) error
	FindByID(ctx context.Context, id string) (*model.Case, error)
	List(ctx context.Context, f *model.CaseFilter) ([]*model.Case, int, error)
	Update(ctx context.Context, c *model.Case) error
	UpdateNextHearing(ctx context.Context, caseID string, date *time.Time) error
	Delete(ctx context.Context, id string) error
	NextCaseNumber(ctx context.Context, year int) (string, error)
}

type caseRepository struct{ q db.Querier }

func NewCaseRepository(q db.Querier) CaseRepository { return &caseRepository{q: q} }

// caseColumns is the canonical SELECT column list — order must match scanCase.
const caseColumns = `
	id, case_number, title, type, status, priority,
	client_id, chamber_id, lead_lawyer_id,
	court, judge, filed_date, next_hearing_date,
	description, created_by, created_at, updated_at`

func (r *caseRepository) Create(ctx context.Context, c *model.Case) error {
	const q = `
		INSERT INTO cases
			(id, case_number, title, type, status, priority,
			 client_id, chamber_id, lead_lawyer_id,
			 court, judge, filed_date, description,
			 created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`
	_, err := r.q.ExecContext(ctx, q,
		c.ID, c.CaseNumber, c.Title, c.Type, c.Status, c.Priority,
		c.ClientID, c.ChamberID, c.LeadLawyerID,
		c.Court, c.Judge, c.FiledDate, c.Description,
		c.CreatedBy, c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (r *caseRepository) FindByID(ctx context.Context, id string) (*model.Case, error) {
	q := fmt.Sprintf(`SELECT %s FROM cases WHERE id = $1`, caseColumns)
	c := &model.Case{}
	err := r.q.QueryRowContext(ctx, q, id).Scan(
		&c.ID, &c.CaseNumber, &c.Title, &c.Type, &c.Status, &c.Priority,
		&c.ClientID, &c.ChamberID, &c.LeadLawyerID,
		&c.Court, &c.Judge, &c.FiledDate, &c.NextHearingDate,
		&c.Description, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return c, nil
}

func (r *caseRepository) List(ctx context.Context, f *model.CaseFilter) ([]*model.Case, int, error) {
	qb := &queryBuilder{}

	if f.ChamberID != "" {
		qb.Add("chamber_id = ?", f.ChamberID)
	}
	if f.Status != "" {
		qb.Add("status = ?", f.Status)
	}
	if f.Type != "" {
		qb.Add("type = ?", f.Type)
	}
	if f.Priority != "" {
		qb.Add("priority = ?", f.Priority)
	}
	if f.ClientID != "" {
		qb.Add("client_id = ?", f.ClientID)
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		qb.Add("(title ILIKE ? OR case_number ILIKE ?)", like, like)
	}
	if f.DateFrom != "" {
		qb.Add("filed_date >= ?", f.DateFrom)
	}
	if f.DateTo != "" {
		qb.Add("filed_date <= ?", f.DateTo)
	}

	var total int
	countQ := fmt.Sprintf("SELECT COUNT(*) FROM cases %s", qb.Where())
	if err := r.q.QueryRowContext(ctx, countQ, qb.Args()...).Scan(&total); err != nil {
		return nil, 0, err
	}

	selectQ := fmt.Sprintf(
		`SELECT %s FROM cases %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		caseColumns, qb.Where(), qb.NextIdx(), qb.NextIdx()+1,
	)
	rows, err := r.q.QueryContext(ctx, selectQ, qb.AppendArgs(f.Limit, f.Offset())...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var cases []*model.Case
	for rows.Next() {
		c := &model.Case{}
		if err := scanCase(rows, c); err != nil {
			return nil, 0, err
		}
		cases = append(cases, c)
	}
	return cases, total, rows.Err()
}

func (r *caseRepository) Update(ctx context.Context, c *model.Case) error {
	c.UpdatedAt = time.Now().UTC()
	const q = `
		UPDATE cases
		SET title=$2, type=$3, status=$4, priority=$5, lead_lawyer_id=$6,
		    court=$7, judge=$8, next_hearing_date=$9, description=$10, updated_at=$11
		WHERE id=$1`
	res, err := r.q.ExecContext(ctx, q,
		c.ID, c.Title, c.Type, c.Status, c.Priority, c.LeadLawyerID,
		c.Court, c.Judge, c.NextHearingDate, c.Description, c.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *caseRepository) UpdateNextHearing(ctx context.Context, caseID string, date *time.Time) error {
	_, err := r.q.ExecContext(ctx,
		`UPDATE cases SET next_hearing_date = $2, updated_at = NOW() WHERE id = $1`,
		caseID, date,
	)
	return err
}

func (r *caseRepository) Delete(ctx context.Context, id string) error {
	res, err := r.q.ExecContext(ctx, `DELETE FROM cases WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *caseRepository) NextCaseNumber(ctx context.Context, year int) (string, error) {
	var number string
	err := r.q.QueryRowContext(ctx, `SELECT next_case_number($1)`, year).Scan(&number)
	return number, err
}

// ── helpers ───────────────────────────────────────────────────────────────────

type rowScanner interface{ Scan(dest ...interface{}) error }

func scanCase(s rowScanner, c *model.Case) error {
	return s.Scan(
		&c.ID, &c.CaseNumber, &c.Title, &c.Type, &c.Status, &c.Priority,
		&c.ClientID, &c.ChamberID, &c.LeadLawyerID,
		&c.Court, &c.Judge, &c.FiledDate, &c.NextHearingDate,
		&c.Description, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
	)
}
