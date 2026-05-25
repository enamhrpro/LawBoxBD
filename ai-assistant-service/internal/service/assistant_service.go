package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"ai-assistant-service/internal/model"
	"ai-assistant-service/internal/openai"
	"ai-assistant-service/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrConversationNotFound = errors.New("conversation not found")
	ErrOpenAIRateLimit      = errors.New("AI service rate limit reached — please try again shortly")
	ErrOpenAIUnavailable    = errors.New("AI service temporarily unavailable")
)

// contextMessageLimit caps the number of history messages sent to OpenAI per request.
// Keeps token usage predictable (each message ≈ 200–800 tokens).
const contextMessageLimit = 10

type AssistantService interface {
	Ask(ctx context.Context, chamberID, userID string, req model.AskRequest) (*model.AskResponse, error)
	SearchLaws(ctx context.Context, req model.SearchRequest) (*model.SearchResponse, error)

	GetConversation(ctx context.Context, chamberID, id string) (*model.ConversationDetail, error)
	ListConversations(ctx context.Context, userID, chamberID string, f model.ConversationFilter) ([]*model.Conversation, int, error)
	DeleteConversation(ctx context.Context, chamberID, id string) error
}

type assistantService struct {
	convRepo repository.ConversationRepository
	msgRepo  repository.MessageRepository
	db       *sql.DB
	ai       *openai.Client
}

func NewAssistantService(
	db *sql.DB,
	ai *openai.Client,
	convRepo repository.ConversationRepository,
	msgRepo repository.MessageRepository,
) AssistantService {
	return &assistantService{
		convRepo: convRepo,
		msgRepo:  msgRepo,
		db:       db,
		ai:       ai,
	}
}

func (s *assistantService) Ask(ctx context.Context, chamberID, userID string, req model.AskRequest) (*model.AskResponse, error) {
	lang := req.Language.OrDefault()

	// ── Resolve / create conversation ────────────────────────────────────────
	var conv *model.Conversation
	if req.ConversationID != nil && *req.ConversationID != "" {
		var err error
		conv, err = s.convRepo.FindByID(ctx, *req.ConversationID, chamberID)
		if errors.Is(err, repository.ErrConversationNotFound) {
			return nil, ErrConversationNotFound
		}
		if err != nil {
			return nil, err
		}
		lang = conv.Language // honour the conversation's language
	} else {
		conv = &model.Conversation{
			ID:        uuid.New().String(),
			ChamberID: chamberID,
			UserID:    userID,
			Title:     truncateTitle(req.Question),
			Language:  lang,
		}
		if err := s.convRepo.Create(ctx, conv); err != nil {
			return nil, fmt.Errorf("create conversation: %w", err)
		}
	}

	// ── Load history ─────────────────────────────────────────────────────────
	history, err := s.msgRepo.ListByConversation(ctx, conv.ID, contextMessageLimit)
	if err != nil {
		return nil, fmt.Errorf("load history: %w", err)
	}

	// ── Build OpenAI message chain ────────────────────────────────────────────
	messages := []openai.ChatMessage{
		{Role: model.RoleSystem, Content: openai.LegalAssistantSystem(string(lang))},
	}
	for _, m := range history {
		messages = append(messages, openai.ChatMessage{Role: m.Role, Content: m.Content})
	}
	messages = append(messages, openai.ChatMessage{Role: model.RoleUser, Content: req.Question})

	// ── Call OpenAI ───────────────────────────────────────────────────────────
	result, err := s.ai.Complete(ctx, messages, 2000, 0.7)
	if err != nil {
		return nil, mapOpenAIError(err)
	}

	answer := result.Choices[0].Message.Content
	tokens := result.Usage.TotalTokens

	// ── Persist both messages atomically ─────────────────────────────────────
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck

	txMsgRepo := repository.NewMessageRepository(tx)

	userMsg := &model.Message{
		ID:             uuid.New().String(),
		ConversationID: conv.ID,
		Role:           model.RoleUser,
		Content:        req.Question,
		Language:       lang,
		Tokens:         0, // prompt tokens counted on assistant side
	}
	if err := txMsgRepo.Create(ctx, userMsg); err != nil {
		return nil, err
	}

	assistantMsg := &model.Message{
		ID:             uuid.New().String(),
		ConversationID: conv.ID,
		Role:           model.RoleAssistant,
		Content:        answer,
		Language:       lang,
		Tokens:         tokens,
	}
	if err := txMsgRepo.Create(ctx, assistantMsg); err != nil {
		return nil, err
	}

	// Touch conversation updated_at
	if _, err := tx.ExecContext(ctx, "UPDATE conversations SET updated_at = NOW() WHERE id = $1", conv.ID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &model.AskResponse{
		ConversationID: conv.ID,
		Message:        assistantMsg,
	}, nil
}

func (s *assistantService) SearchLaws(ctx context.Context, req model.SearchRequest) (*model.SearchResponse, error) {
	lang := req.Language.OrDefault()

	messages := []openai.ChatMessage{
		{Role: model.RoleSystem, Content: openai.LawSearchSystem(string(lang))},
		{Role: model.RoleUser, Content: req.Query},
	}

	// Lower temperature for more deterministic, authoritative law citations.
	result, err := s.ai.Complete(ctx, messages, 2500, 0.2)
	if err != nil {
		return nil, mapOpenAIError(err)
	}

	return &model.SearchResponse{
		Query:    req.Query,
		Language: lang,
		Answer:   result.Choices[0].Message.Content,
		Tokens:   result.Usage.TotalTokens,
	}, nil
}

func (s *assistantService) GetConversation(ctx context.Context, chamberID, id string) (*model.ConversationDetail, error) {
	conv, err := s.convRepo.FindByID(ctx, id, chamberID)
	if errors.Is(err, repository.ErrConversationNotFound) {
		return nil, ErrConversationNotFound
	}
	if err != nil {
		return nil, err
	}
	// Load full history (no limit for retrieval, only for AI context)
	msgs, err := s.msgRepo.ListByConversation(ctx, id, 1000)
	if err != nil {
		return nil, err
	}
	return &model.ConversationDetail{Conversation: conv, Messages: msgs}, nil
}

func (s *assistantService) ListConversations(ctx context.Context, userID, chamberID string, f model.ConversationFilter) ([]*model.Conversation, int, error) {
	return s.convRepo.List(ctx, userID, chamberID, f)
}

func (s *assistantService) DeleteConversation(ctx context.Context, chamberID, id string) error {
	err := s.convRepo.Delete(ctx, id, chamberID)
	if errors.Is(err, repository.ErrConversationNotFound) {
		return ErrConversationNotFound
	}
	return err
}

// ── helpers ───────────────────────────────────────────────────────────────────

func truncateTitle(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= 80 {
		return s
	}
	runes := []rune(s)
	cut := string(runes[:80])
	// Trim at last space so we don't cut mid-word
	if idx := strings.LastIndex(cut, " "); idx > 40 {
		cut = cut[:idx]
	}
	return cut + "…"
}

func mapOpenAIError(err error) error {
	switch {
	case errors.Is(err, openai.ErrRateLimited):
		return ErrOpenAIRateLimit
	case errors.Is(err, openai.ErrUnauthorized):
		return fmt.Errorf("AI service configuration error")
	default:
		return ErrOpenAIUnavailable
	}
}
