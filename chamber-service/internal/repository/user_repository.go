package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"chamber-service/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, u *model.User) error
	FindByID(ctx context.Context, id string) (*model.User, error)
	FindByEmailInChamber(ctx context.Context, email, chamberID string) (*model.User, error)
	ListByChamber(ctx context.Context, chamberID string, offset, limit int) ([]*model.User, int, error)
	Update(ctx context.Context, u *model.User) error
	Delete(ctx context.Context, id, chamberID string) error
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, u *model.User) error {
	query := `
		INSERT INTO users (id, chamber_id, name, email, password, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.ExecContext(ctx, query,
		u.ID, u.ChamberID, u.Name, u.Email, u.Password,
		u.Role, u.IsActive, u.CreatedAt, u.UpdatedAt,
	)
	return err
}

func (r *userRepository) FindByID(ctx context.Context, id string) (*model.User, error) {
	query := `
		SELECT id, chamber_id, name, email, password, role, is_active, created_at, updated_at
		FROM users WHERE id = $1
	`
	u := &model.User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID, &u.ChamberID, &u.Name, &u.Email, &u.Password,
		&u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

func (r *userRepository) FindByEmailInChamber(ctx context.Context, email, chamberID string) (*model.User, error) {
	query := `
		SELECT id, chamber_id, name, email, password, role, is_active, created_at, updated_at
		FROM users WHERE email = $1 AND chamber_id = $2
	`
	u := &model.User{}
	err := r.db.QueryRowContext(ctx, query, email, chamberID).Scan(
		&u.ID, &u.ChamberID, &u.Name, &u.Email, &u.Password,
		&u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

func (r *userRepository) ListByChamber(ctx context.Context, chamberID string, offset, limit int) ([]*model.User, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM users WHERE chamber_id = $1`, chamberID,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, chamber_id, name, email, password, role, is_active, created_at, updated_at
		 FROM users
		 WHERE chamber_id = $1
		 ORDER BY created_at DESC
		 LIMIT $2 OFFSET $3`,
		chamberID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		u := &model.User{}
		if err := rows.Scan(
			&u.ID, &u.ChamberID, &u.Name, &u.Email, &u.Password,
			&u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

func (r *userRepository) Update(ctx context.Context, u *model.User) error {
	u.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE users
		SET name=$3, role=$4, is_active=$5, updated_at=$6
		WHERE id=$1 AND chamber_id=$2
	`
	res, err := r.db.ExecContext(ctx, query,
		u.ID, u.ChamberID, u.Name, u.Role, u.IsActive, u.UpdatedAt,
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

func (r *userRepository) Delete(ctx context.Context, id, chamberID string) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM users WHERE id = $1 AND chamber_id = $2`, id, chamberID,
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
