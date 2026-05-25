package llm

import "context"

// Provider identifies the LLM backend.
type Provider string

const (
	ProviderOpenAI Provider = "openai"
	ProviderGemini Provider = "gemini"
	ProviderClaude Provider = "claude"
)

// ChatMessage is a provider-agnostic message.
type ChatMessage struct {
	Role    string `json:"role"`    // user | assistant | system
	Content string `json:"content"`
}

// CompletionRequest is the unified request format.
type CompletionRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens"`
	Temperature float64       `json:"temperature"`
	Stream      bool          `json:"stream"`
}

// CompletionResponse is the unified response format.
type CompletionResponse struct {
	Content          string   `json:"content"`
	Provider         Provider `json:"provider"`
	Model            string   `json:"model"`
	PromptTokens     int      `json:"prompt_tokens"`
	CompletionTokens int      `json:"completion_tokens"`
	TotalTokens      int      `json:"total_tokens"`
}

// LLMClient is the interface every provider must implement.
type LLMClient interface {
	Complete(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error)
	Provider() Provider
	DefaultModel() string
}
