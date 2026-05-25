package repository

import (
	"context"
	"fmt"

	"ai-assistant-service/internal/db"
	"ai-assistant-service/internal/model"
)

type MessageRepository interface {
	Create(ctx context.Context, m *model.Message) error
	// ListByConversation returns messages ordered oldest-first, capped at limit (for context window).
	ListByConversation(ctx context.Context, conversationID string, limit int) ([]*model.Message, error)
	// CountByConversation returns total message count (for UI display).
	CountByConversation(ctx context.Context, conversationID string) (int, error)
}

type messageRepo struct {
	q db.Querier
}

func NewMessageRepository(q db.Querier) MessageRepository {
	return &messageRepo{q: q}
}

func (r *messageRepo) Create(ctx context.Context, m *model.Message) error {
	_, err := r.q.ExecContext(ctx,
		`INSERT INTO messages (id, conversation_id, role, content, language, tokens)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		m.ID, m.ConversationID, m.Role, m.Content, m.Language, m.Tokens,
	)
	return err
}

func (r *messageRepo) ListByConversation(ctx context.Context, conversationID string, limit int) ([]*model.Message, error) {
	// Fetch the most recent `limit` messages, then reverse for chronological order.
	rows, err := r.q.QueryContext(ctx,
		fmt.Sprintf(`SELECT id, conversation_id, role, content, language, tokens, created_at
		             FROM (
		                 SELECT * FROM messages WHERE conversation_id = $1
		                 ORDER BY created_at DESC LIMIT $2
		             ) sub
		             ORDER BY created_at ASC`),
		conversationID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []*model.Message
	for rows.Next() {
		var m model.Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.Language, &m.Tokens, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, &m)
	}
	return msgs, rows.Err()
}

func (r *messageRepo) CountByConversation(ctx context.Context, conversationID string) (int, error) {
	var count int
	err := r.q.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM messages WHERE conversation_id = $1", conversationID,
	).Scan(&count)
	return count, err
}
