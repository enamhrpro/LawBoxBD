package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ai-assistant-service/internal/db"
	"ai-assistant-service/internal/model"
)

var ErrConversationNotFound = errors.New("conversation not found")

type ConversationRepository interface {
	Create(ctx context.Context, c *model.Conversation) error
	FindByID(ctx context.Context, id, chamberID string) (*model.Conversation, error)
	List(ctx context.Context, userID, chamberID string, f model.ConversationFilter) ([]*model.Conversation, int, error)
	Delete(ctx context.Context, id, chamberID string) error
}

type conversationRepo struct {
	q db.Querier
}

func NewConversationRepository(q db.Querier) ConversationRepository {
	return &conversationRepo{q: q}
}

func (r *conversationRepo) Create(ctx context.Context, c *model.Conversation) error {
	_, err := r.q.ExecContext(ctx,
		`INSERT INTO conversations (id, chamber_id, user_id, title, language)
		 VALUES ($1, $2, $3, $4, $5)`,
		c.ID, c.ChamberID, c.UserID, c.Title, c.Language,
	)
	return err
}

func (r *conversationRepo) FindByID(ctx context.Context, id, chamberID string) (*model.Conversation, error) {
	var qb queryBuilder
	qb.Add("id = ?", id)
	if chamberID != "" {
		qb.Add("chamber_id = ?", chamberID)
	}
	row := r.q.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT id, chamber_id, user_id, title, language, created_at, updated_at
		             FROM conversations %s`, qb.Where()),
		qb.Args()...,
	)
	return scanConversation(row)
}

func (r *conversationRepo) List(ctx context.Context, userID, chamberID string, f model.ConversationFilter) ([]*model.Conversation, int, error) {
	f.Normalize()
	var qb queryBuilder
	qb.Add("user_id = ?", userID)
	if chamberID != "" {
		qb.Add("chamber_id = ?", chamberID)
	}
	if f.Lang != "" {
		qb.Add("language = ?", f.Lang)
	}

	var total int
	if err := r.q.QueryRowContext(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM conversations %s", qb.Where()),
		qb.Args()...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []*model.Conversation{}, 0, nil
	}

	li, oi := qb.NextIdx(), qb.NextIdx()+1
	rows, err := r.q.QueryContext(ctx,
		fmt.Sprintf(`SELECT id, chamber_id, user_id, title, language, created_at, updated_at
		             FROM conversations %s ORDER BY updated_at DESC LIMIT $%d OFFSET $%d`,
			qb.Where(), li, oi),
		append(qb.Args(), f.Limit, f.Offset())...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*model.Conversation
	for rows.Next() {
		c, err := scanConversation(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, c)
	}
	return out, total, rows.Err()
}

func (r *conversationRepo) Delete(ctx context.Context, id, chamberID string) error {
	var qb queryBuilder
	qb.Add("id = ?", id)
	if chamberID != "" {
		qb.Add("chamber_id = ?", chamberID)
	}
	res, err := r.q.ExecContext(ctx,
		fmt.Sprintf("DELETE FROM conversations %s", qb.Where()),
		qb.Args()...,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrConversationNotFound
	}
	return nil
}

type scanner interface{ Scan(...interface{}) error }

func scanConversation(row scanner) (*model.Conversation, error) {
	var c model.Conversation
	err := row.Scan(&c.ID, &c.ChamberID, &c.UserID, &c.Title, &c.Language, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrConversationNotFound
	}
	return &c, err
}
