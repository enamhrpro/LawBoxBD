package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"billing-service/internal/db"
	"billing-service/internal/model"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, s *model.Subscription) error
	FindByID(ctx context.Context, id string) (*model.Subscription, error)
	FindActiveByChamber(ctx context.Context, chamberID string) (*model.Subscription, error)
	List(ctx context.Context, f *model.SubscriptionFilter) ([]*model.Subscription, int, error)
	UpdateStatus(ctx context.Context, id string, status model.SubscriptionStatus) error
	Renew(ctx context.Context, id string, expiresAt interface{}) error
}

type SubPaymentRepository interface {
	Create(ctx context.Context, sp *model.SubscriptionPayment) error
	ListBySubscription(ctx context.Context, subscriptionID string) ([]*model.SubscriptionPayment, error)
}

// ── Subscription ─────────────────────────────────────────────────────────────

type subscriptionRepository struct{ q db.Querier }

func NewSubscriptionRepository(q db.Querier) SubscriptionRepository {
	return &subscriptionRepository{q: q}
}

const subCols = `id, chamber_id, plan, status, amount, currency, billing_cycle, started_at, expires_at, auto_renew, created_by, created_at, updated_at`

func (r *subscriptionRepository) Create(ctx context.Context, s *model.Subscription) error {
	const q = `
		INSERT INTO subscriptions
			(id, chamber_id, plan, status, amount, currency, billing_cycle,
			 started_at, expires_at, auto_renew, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`
	_, err := r.q.ExecContext(ctx, q,
		s.ID, s.ChamberID, s.Plan, s.Status, s.Amount, s.Currency, s.BillingCycle,
		s.StartedAt, s.ExpiresAt, s.AutoRenew, s.CreatedBy, s.CreatedAt, s.UpdatedAt,
	)
	return err
}

func (r *subscriptionRepository) FindByID(ctx context.Context, id string) (*model.Subscription, error) {
	q := fmt.Sprintf(`SELECT %s FROM subscriptions WHERE id = $1`, subCols)
	return r.scanOne(r.q.QueryRowContext(ctx, q, id))
}

func (r *subscriptionRepository) FindActiveByChamber(ctx context.Context, chamberID string) (*model.Subscription, error) {
	q := fmt.Sprintf(
		`SELECT %s FROM subscriptions WHERE chamber_id=$1 AND status='active' ORDER BY expires_at DESC LIMIT 1`,
		subCols,
	)
	return r.scanOne(r.q.QueryRowContext(ctx, q, chamberID))
}

func (r *subscriptionRepository) List(ctx context.Context, f *model.SubscriptionFilter) ([]*model.Subscription, int, error) {
	qb := &queryBuilder{}
	if f.ChamberID != "" {
		qb.Add("chamber_id = ?", f.ChamberID)
	}
	if f.Plan != "" {
		qb.Add("plan = ?", f.Plan)
	}
	if f.Status != "" {
		qb.Add("status = ?", f.Status)
	}

	var total int
	if err := r.q.QueryRowContext(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM subscriptions %s", qb.Where()),
		qb.Args()...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.q.QueryContext(ctx,
		fmt.Sprintf(
			`SELECT %s FROM subscriptions %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
			subCols, qb.Where(), qb.NextIdx(), qb.NextIdx()+1,
		),
		qb.AppendArgs(f.Limit, f.Offset())...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*model.Subscription
	for rows.Next() {
		s, err := r.scanOne(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, s)
	}
	return out, total, rows.Err()
}

func (r *subscriptionRepository) UpdateStatus(ctx context.Context, id string, status model.SubscriptionStatus) error {
	_, err := r.q.ExecContext(ctx,
		`UPDATE subscriptions SET status=$2, updated_at=NOW() WHERE id=$1`, id, status,
	)
	return err
}

func (r *subscriptionRepository) Renew(ctx context.Context, id string, expiresAt interface{}) error {
	_, err := r.q.ExecContext(ctx,
		`UPDATE subscriptions SET expires_at=$2, status='active', updated_at=NOW() WHERE id=$1`,
		id, expiresAt,
	)
	return err
}

func (r *subscriptionRepository) scanOne(s rowScanner) (*model.Subscription, error) {
	sub := &model.Subscription{}
	err := s.Scan(
		&sub.ID, &sub.ChamberID, &sub.Plan, &sub.Status, &sub.Amount, &sub.Currency,
		&sub.BillingCycle, &sub.StartedAt, &sub.ExpiresAt, &sub.AutoRenew,
		&sub.CreatedBy, &sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return sub, nil
}

// ── SubscriptionPayment ───────────────────────────────────────────────────────

type subPaymentRepository struct{ q db.Querier }

func NewSubPaymentRepository(q db.Querier) SubPaymentRepository {
	return &subPaymentRepository{q: q}
}

func (r *subPaymentRepository) Create(ctx context.Context, sp *model.SubscriptionPayment) error {
	const q = `
		INSERT INTO subscription_payments
			(id, subscription_id, chamber_id, amount, plan, months, method, reference,
			 valid_from, valid_until, recorded_by, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`
	_, err := r.q.ExecContext(ctx, q,
		sp.ID, sp.SubscriptionID, sp.ChamberID, sp.Amount, sp.Plan, sp.Months, sp.Method,
		sp.Reference, sp.ValidFrom, sp.ValidUntil, sp.RecordedBy, sp.CreatedAt,
	)
	return err
}

func (r *subPaymentRepository) ListBySubscription(ctx context.Context, subscriptionID string) ([]*model.SubscriptionPayment, error) {
	rows, err := r.q.QueryContext(ctx,
		`SELECT id, subscription_id, chamber_id, amount, plan, months, method, reference,
		        valid_from, valid_until, recorded_by, created_at
		 FROM subscription_payments WHERE subscription_id=$1 ORDER BY created_at DESC`,
		subscriptionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*model.SubscriptionPayment
	for rows.Next() {
		sp := &model.SubscriptionPayment{}
		if err := rows.Scan(
			&sp.ID, &sp.SubscriptionID, &sp.ChamberID, &sp.Amount, &sp.Plan, &sp.Months,
			&sp.Method, &sp.Reference, &sp.ValidFrom, &sp.ValidUntil, &sp.RecordedBy, &sp.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, sp)
	}
	return out, rows.Err()
}
