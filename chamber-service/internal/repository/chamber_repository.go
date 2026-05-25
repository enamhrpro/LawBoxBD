package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"chamber-service/internal/model"
)

type ChamberRepository interface {
	Create(ctx context.Context, c *model.Chamber) error
	FindByID(ctx context.Context, id string) (*model.Chamber, error)
	FindBySlug(ctx context.Context, slug string) (*model.Chamber, error)
	List(ctx context.Context, offset, limit int) ([]*model.Chamber, int, error)
	Update(ctx context.Context, c *model.Chamber) error
	Delete(ctx context.Context, id string) error
}

type chamberRepository struct {
	db *sql.DB
}

func NewChamberRepository(db *sql.DB) ChamberRepository {
	return &chamberRepository{db: db}
}

func (r *chamberRepository) Create(ctx context.Context, c *model.Chamber) error {
	query := `
		INSERT INTO chambers (id, name, slug, plan, status, admin_email, phone, address, paid_until, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.ExecContext(ctx, query,
		c.ID, c.Name, c.Slug, c.Plan, c.Status,
		c.AdminEmail, c.Phone, c.Address, c.PaidUntil,
		c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (r *chamberRepository) FindByID(ctx context.Context, id string) (*model.Chamber, error) {
	return r.scanOne(ctx,
		`SELECT id, name, slug, plan, status, admin_email, phone, address, paid_until, created_at, updated_at
		 FROM chambers WHERE id = $1`, id)
}

func (r *chamberRepository) FindBySlug(ctx context.Context, slug string) (*model.Chamber, error) {
	return r.scanOne(ctx,
		`SELECT id, name, slug, plan, status, admin_email, phone, address, paid_until, created_at, updated_at
		 FROM chambers WHERE slug = $1`, slug)
}

func (r *chamberRepository) List(ctx context.Context, offset, limit int) ([]*model.Chamber, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM chambers`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, slug, plan, status, admin_email, phone, address, paid_until, created_at, updated_at
		 FROM chambers ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var chambers []*model.Chamber
	for rows.Next() {
		c := &model.Chamber{}
		if err := scanChamber(rows, c); err != nil {
			return nil, 0, err
		}
		chambers = append(chambers, c)
	}
	return chambers, total, rows.Err()
}

func (r *chamberRepository) Update(ctx context.Context, c *model.Chamber) error {
	c.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE chambers
		SET name=$2, plan=$3, status=$4, phone=$5, address=$6, updated_at=$7
		WHERE id=$1
	`
	res, err := r.db.ExecContext(ctx, query,
		c.ID, c.Name, c.Plan, c.Status, c.Phone, c.Address, c.UpdatedAt,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *chamberRepository) Delete(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM chambers WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func (r *chamberRepository) scanOne(ctx context.Context, query, arg string) (*model.Chamber, error) {
	row := r.db.QueryRowContext(ctx, query, arg)
	c := &model.Chamber{}
	if err := scanChamber(row, c); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return c, nil
}

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanChamber(s scanner, c *model.Chamber) error {
	return s.Scan(
		&c.ID, &c.Name, &c.Slug, &c.Plan, &c.Status,
		&c.AdminEmail, &c.Phone, &c.Address, &c.PaidUntil,
		&c.CreatedAt, &c.UpdatedAt,
	)
}
