package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"billing-service/internal/db"
	"billing-service/internal/model"
)

type InvoiceRepository interface {
	Create(ctx context.Context, inv *model.Invoice) error
	FindByID(ctx context.Context, id string) (*model.Invoice, error)
	List(ctx context.Context, f *model.InvoiceFilter) ([]*model.Invoice, int, error)
	Update(ctx context.Context, inv *model.Invoice) error
	UpdatePayment(ctx context.Context, id string, paid float64, status model.InvoiceStatus, paidDate *time.Time) error
	Delete(ctx context.Context, id string) error
	NextInvoiceNumber(ctx context.Context, year int) (string, error)
	Stats(ctx context.Context, chamberID string) (*model.InvoiceStats, error)
}

type invoiceRepository struct{ q db.Querier }

func NewInvoiceRepository(q db.Querier) InvoiceRepository { return &invoiceRepository{q: q} }

const invoiceCols = `
	id, invoice_number, case_id, client_id, chamber_id,
	amount, paid, status, currency,
	due_date, paid_date, description, items, notes,
	created_by, created_at, updated_at`

func (r *invoiceRepository) Create(ctx context.Context, inv *model.Invoice) error {
	items := inv.Items
	if len(items) == 0 {
		items = json.RawMessage("[]")
	}
	const q = `
		INSERT INTO invoices
			(id, invoice_number, case_id, client_id, chamber_id,
			 amount, paid, status, currency,
			 due_date, description, items, notes,
			 created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`
	_, err := r.q.ExecContext(ctx, q,
		inv.ID, inv.InvoiceNumber, inv.CaseID, inv.ClientID, inv.ChamberID,
		inv.Amount, inv.Paid, inv.Status, inv.Currency,
		inv.DueDate, inv.Description, []byte(items), inv.Notes,
		inv.CreatedBy, inv.CreatedAt, inv.UpdatedAt,
	)
	return err
}

func (r *invoiceRepository) FindByID(ctx context.Context, id string) (*model.Invoice, error) {
	q := fmt.Sprintf(`SELECT %s FROM invoices WHERE id = $1`, invoiceCols)
	return r.scanOne(r.q.QueryRowContext(ctx, q, id))
}

func (r *invoiceRepository) List(ctx context.Context, f *model.InvoiceFilter) ([]*model.Invoice, int, error) {
	qb := &queryBuilder{}
	if f.ChamberID != "" {
		qb.Add("chamber_id = ?", f.ChamberID)
	}
	if f.CaseID != "" {
		qb.Add("case_id = ?", f.CaseID)
	}
	if f.ClientID != "" {
		qb.Add("client_id = ?", f.ClientID)
	}
	if f.Status != "" {
		qb.Add("status = ?", f.Status)
	}
	if f.DateFrom != "" {
		qb.Add("due_date >= ?", f.DateFrom)
	}
	if f.DateTo != "" {
		qb.Add("due_date <= ?", f.DateTo)
	}

	var total int
	if err := r.q.QueryRowContext(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM invoices %s", qb.Where()),
		qb.Args()...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.q.QueryContext(ctx,
		fmt.Sprintf(
			`SELECT %s FROM invoices %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
			invoiceCols, qb.Where(), qb.NextIdx(), qb.NextIdx()+1,
		),
		qb.AppendArgs(f.Limit, f.Offset())...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*model.Invoice
	for rows.Next() {
		inv, err := r.scanOne(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, inv)
	}
	return out, total, rows.Err()
}

func (r *invoiceRepository) Update(ctx context.Context, inv *model.Invoice) error {
	inv.UpdatedAt = time.Now().UTC()
	const q = `
		UPDATE invoices
		SET due_date=$2, description=$3, notes=$4, status=$5, updated_at=$6
		WHERE id=$1`
	res, err := r.q.ExecContext(ctx, q,
		inv.ID, inv.DueDate, inv.Description, inv.Notes, inv.Status, inv.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *invoiceRepository) UpdatePayment(ctx context.Context, id string, paid float64, status model.InvoiceStatus, paidDate *time.Time) error {
	const q = `
		UPDATE invoices
		SET paid=$2, status=$3, paid_date=$4, updated_at=NOW()
		WHERE id=$1`
	_, err := r.q.ExecContext(ctx, q, id, paid, status, paidDate)
	return err
}

func (r *invoiceRepository) Delete(ctx context.Context, id string) error {
	res, err := r.q.ExecContext(ctx, `DELETE FROM invoices WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *invoiceRepository) NextInvoiceNumber(ctx context.Context, year int) (string, error) {
	var num string
	err := r.q.QueryRowContext(ctx, `SELECT next_invoice_number($1)`, year).Scan(&num)
	return num, err
}

func (r *invoiceRepository) Stats(ctx context.Context, chamberID string) (*model.InvoiceStats, error) {
	var (
		q    string
		args []interface{}
	)
	if chamberID == "*" {
		// masteradmin global: aggregate across all chambers
		q = `
			SELECT
				COALESCE(SUM(amount), 0)                                AS total_billed,
				COALESCE(SUM(paid), 0)                                  AS total_paid,
				COALESCE(SUM(amount - paid), 0)                         AS total_due,
				COUNT(*) FILTER (WHERE status IN ('unpaid','partial'))   AS pending_count,
				COUNT(*) FILTER (WHERE status = 'overdue')              AS overdue_count
			FROM invoices`
	} else {
		q = `
			SELECT
				COALESCE(SUM(amount), 0)                                AS total_billed,
				COALESCE(SUM(paid), 0)                                  AS total_paid,
				COALESCE(SUM(amount - paid), 0)                         AS total_due,
				COUNT(*) FILTER (WHERE status IN ('unpaid','partial'))   AS pending_count,
				COUNT(*) FILTER (WHERE status = 'overdue')              AS overdue_count
			FROM invoices
			WHERE chamber_id = $1`
		args = append(args, chamberID)
	}

	s := &model.InvoiceStats{}
	err := r.q.QueryRowContext(ctx, q, args...).Scan(
		&s.TotalBilled, &s.TotalPaid, &s.TotalDue, &s.PendingCount, &s.OverdueCount,
	)
	return s, err
}

// ── scanner helpers ───────────────────────────────────────────────────────────

type rowScanner interface{ Scan(dest ...interface{}) error }

func (r *invoiceRepository) scanOne(s rowScanner) (*model.Invoice, error) {
	inv := &model.Invoice{}
	var itemsRaw []byte
	err := s.Scan(
		&inv.ID, &inv.InvoiceNumber, &inv.CaseID, &inv.ClientID, &inv.ChamberID,
		&inv.Amount, &inv.Paid, &inv.Status, &inv.Currency,
		&inv.DueDate, &inv.PaidDate, &inv.Description, &itemsRaw, &inv.Notes,
		&inv.CreatedBy, &inv.CreatedAt, &inv.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if len(itemsRaw) > 0 {
		inv.Items = json.RawMessage(itemsRaw)
	} else {
		inv.Items = json.RawMessage("[]")
	}
	inv.Balance = math.Round((inv.Amount-inv.Paid)*100) / 100
	return inv, nil
}
