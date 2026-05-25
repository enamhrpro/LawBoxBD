package config

import (
	"fmt"
	"os"
)

type Config struct {
	ServerPort   string
	AppEnv       string
	DSN          string
	JWTSecret    string

	// OpenAI (primary, backward compatible)
	OpenAIKey     string
	OpenAIModel   string
	OpenAIBaseURL string

	// Gemini (optional)
	GeminiAPIKey string
	GeminiModel  string

	// Claude / Anthropic (optional)
	AnthropicAPIKey string
	ClaudeModel     string

	// LLM routing
	LLMPrimary   string // openai | gemini | claude
	LLMStrategy  string // primary | cost | fallback

	// RAG integration
	RAGServiceURL string
	RAGEnabled    bool
	RAGTopK       int
}

func Load() (*Config, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	aiKey := os.Getenv("OPENAI_API_KEY")
	if aiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY is required")
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "secret"),
		getEnv("DB_NAME", "ai_db"),
		getEnv("DB_SSLMODE", "disable"),
	)

	ragTopK := 5
	if v := os.Getenv("RAG_TOP_K"); v != "" {
		fmt.Sscanf(v, "%d", &ragTopK)
	}

	return &Config{
		ServerPort:    getEnv("SERVER_PORT", "8085"),
		AppEnv:        getEnv("APP_ENV", "development"),
		DSN:           dsn,
		JWTSecret:     secret,

		OpenAIKey:     aiKey,
		OpenAIModel:   getEnv("OPENAI_MODEL", "gpt-4o-mini"),
		OpenAIBaseURL: getEnv("OPENAI_BASE_URL", "https://api.openai.com/v1"),

		GeminiAPIKey: getEnv("GEMINI_API_KEY", ""),
		GeminiModel:  getEnv("GEMINI_MODEL", "gemini-1.5-flash"),

		AnthropicAPIKey: getEnv("ANTHROPIC_API_KEY", ""),
		ClaudeModel:     getEnv("CLAUDE_MODEL", "claude-sonnet-4-6"),

		LLMPrimary:  getEnv("LLM_PRIMARY", "openai"),
		LLMStrategy: getEnv("LLM_STRATEGY", "fallback"),

		RAGServiceURL: getEnv("RAG_SERVICE_URL", "http://rag-service:8087"),
		RAGEnabled:    getEnv("RAG_ENABLED", "true") == "true",
		RAGTopK:       ragTopK,
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
