package model

import "time"

type Language string

const (
	LangEnglish Language = "en"
	LangBangla  Language = "bn"
)

func (l Language) Valid() bool {
	return l == LangEnglish || l == LangBangla
}

func (l Language) OrDefault() Language {
	if l == LangBangla {
		return LangBangla
	}
	return LangEnglish
}

// Role mirrors OpenAI message roles.
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleSystem    = "system"
)

type Conversation struct {
	ID        string    `json:"id"`
	ChamberID string    `json:"chamber_id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	Language  Language  `json:"language"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	Role           string    `json:"role"`
	Content        string    `json:"content"`
	Language       Language  `json:"language"`
	Tokens         int       `json:"tokens"`
	CreatedAt      time.Time `json:"created_at"`
}

// ConversationDetail is a conversation with its messages.
type ConversationDetail struct {
	*Conversation
	Messages []*Message `json:"messages"`
}

// ── Request / Response types ──────────────────────────────────────────────────

type AskRequest struct {
	ConversationID *string  `json:"conversation_id"`
	Question       string   `json:"question" binding:"required,min=3"`
	Language       Language `json:"language"`
}

type AskResponse struct {
	ConversationID string   `json:"conversation_id"`
	Message        *Message `json:"message"`
}

type SearchRequest struct {
	Query    string   `json:"query" binding:"required,min=3"`
	Language Language `json:"language"`
}

type SearchResponse struct {
	Query    string   `json:"query"`
	Language Language `json:"language"`
	Answer   string   `json:"answer"`
	Tokens   int      `json:"tokens"`
}
