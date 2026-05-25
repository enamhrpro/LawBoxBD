package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Upstream struct {
	Auth         string
	Chamber      string
	Case         string
	Billing      string
	Document     string
	AIAssistant  string
	// New services (Phase 4 additions)
	Knowledge    string
	RAG          string
	Search       string
	OCR          string
	Workflow     string
	Notification string
	Analytics    string
	Audit        string
}

type RateLimit struct {
	RequestsPerMinute int
	Window            time.Duration
	CleanupInterval   time.Duration
}

type Config struct {
	ServerPort    string
	AppEnv        string
	JWTSecret     string
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
	Upstream      Upstream
	RateLimit     RateLimit
}

func Load() (*Config, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	rpm, err := strconv.Atoi(getEnv("RATE_LIMIT_RPM", "100"))
	if err != nil || rpm < 1 {
		rpm = 100
	}

	return &Config{
		ServerPort:   getEnv("SERVER_PORT", "8000"),
		AppEnv:       getEnv("APP_ENV", "development"),
		JWTSecret:    secret,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 90 * time.Second, // generous for AI calls
		Upstream: Upstream{
			Auth:         getEnv("AUTH_SERVICE_URL",         "http://localhost:8080"),
			Chamber:      getEnv("CHAMBER_SERVICE_URL",      "http://localhost:8081"),
			Case:         getEnv("CASE_SERVICE_URL",         "http://localhost:8082"),
			Billing:      getEnv("BILLING_SERVICE_URL",      "http://localhost:8083"),
			Document:     getEnv("DOCUMENT_SERVICE_URL",     "http://localhost:8084"),
			AIAssistant:  getEnv("AI_SERVICE_URL",           "http://localhost:8085"),
			Knowledge:    getEnv("KNOWLEDGE_SERVICE_URL",    "http://localhost:8086"),
			RAG:          getEnv("RAG_SERVICE_URL",          "http://localhost:8087"),
			Search:       getEnv("SEARCH_SERVICE_URL",       "http://localhost:8088"),
			OCR:          getEnv("OCR_SERVICE_URL",          "http://localhost:8089"),
			Workflow:     getEnv("WORKFLOW_SERVICE_URL",     "http://localhost:8090"),
			Notification: getEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8091"),
			Analytics:    getEnv("ANALYTICS_SERVICE_URL",   "http://localhost:8092"),
			Audit:        getEnv("AUDIT_SERVICE_URL",        "http://localhost:8093"),
		},
		RateLimit: RateLimit{
			RequestsPerMinute: rpm,
			Window:            time.Minute,
			CleanupInterval:   5 * time.Minute,
		},
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
