package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"billing-service/internal/db"
	"billing-service/internal/model"
)

type PaymentRepository interface {
	Create(ctx context.Context, p *model.Payment) error
	FindByID(ctx context.Context, id string) (*model.Payment, error)
	FindByIntentID(ctx context.Context, intentID string) (*model.Payment, error)
	ListByInvoice(ctx context.Context, invoiceID string) ([]*model.Payment, error)
	UpdateStatus(ctx context.Context, id string, status model.PaymentStatus) error
}

type paymentRepository struct{ q db.Querier }

func NewPaymentRepository(q db.Querier) PaymentRepository { return &paymentRepository{q: q} }

const paymentCols = `id, invoice_id, chamber_id, amount, method, reference, intent_id, status, notes, paid_at, recorded_by, created_at`

func (r *paymentRepository) Create(ctx context.Context, p *model.Payment) error {
	const q = `
		INSERT INTO payments
			(id, invoice_id, chamber_id, amount, method, reference, intent_id, status, notes, paid_at, recorded_by, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`
	_, err := r.q.ExecContext(ctx, q,
		p.ID, p.InvoiceID, p.ChamberID, p.Amount, p.Method,
		p.Reference, p.IntentID, p.Status, p.Notes,
		p.PaidAt, p.RecordedBy, p.CreatedAt,
	)
	return err
}

func (r *paymentRepository) FindByID(ctx context.Context, id string) (*model.Payment, error) {
	q := fmt.Sprintf(`SELECT %s FROM payments WHERE id = $1`, paymentCols)
	return r.scanOne(r.q.QueryRowContext(ctx, q, id))
}

func (r *paymentRepository) FindByIntentID(ctx context.Context, intentID string) (*model.Payment, error) {
	q := fmt.Sprintf(`SELECT %s FROM payments WHERE intent_id = $1`, paymentCols)
	return r.scanOne(r.q.QueryRowContext(ctx, q, intentID))
}

func (r *paymentRepository) ListByInvoice(ctx context.Context, invoiceID string) ([]*model.Payment, error) {
	q := fmt.Sprintf(`SELECT %s FROM payments WHERE invoice_id = $1 ORDER BY created_at DESC`, paymentCols)
	rows, err := r.q.QueryContext(ctx, q, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*model.Payment
	for rows.Next() {
		p := &model.Payment{}
		if err := scanPayment(rows, p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *paymentRepository) UpdateStatus(ctx context.Context, id string, status model.PaymentStatus) error {
	_, err := r.q.ExecContext(ctx,
		`UPDATE payments SET status = $2 WHERE id = $1`, id, status,
	)
	return err
}

func (r *paymentRepository) scanOne(s rowScanner) (*model.Payment, error) {
	p := &model.Payment{}
	if err := scanPayment(s, p); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func scanPayment(s rowScanner, p *model.Payment) error {
	return s.Scan(
		&p.ID, &p.InvoiceID, &p.ChamberID, &p.Amount, &p.Method,
		&p.Reference, &p.IntentID, &p.Status, &p.Notes,
		&p.PaidAt, &p.RecordedBy, &p.CreatedAt,
	)
}
