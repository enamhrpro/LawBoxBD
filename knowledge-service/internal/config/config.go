package config

import (
	"fmt"
	"os"
)

type Config struct {
	ServerPort    string
	AppEnv        string
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	DBSSLMode     string
	JWTSecret     string
	QdrantURL      string
	EmbeddingURL   string
	StorageDir     string
	RAGServiceURL  string
}

func Load() (*Config, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	return &Config{
		ServerPort:   getEnv("SERVER_PORT", "8086"),
		AppEnv:       getEnv("APP_ENV", "development"),
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnv("DB_PORT", "5432"),
		DBUser:       getEnv("DB_USER", "postgres"),
		DBPassword:   getEnv("DB_PASSWORD", "secret"),
		DBName:       getEnv("DB_NAME", "knowledge_db"),
		DBSSLMode:    getEnv("DB_SSLMODE", "disable"),
		JWTSecret:    secret,
		QdrantURL:     getEnv("QDRANT_URL", "http://qdrant:6333"),
		EmbeddingURL:  getEnv("EMBEDDING_URL", "http://embedding-svc:8200"),
		StorageDir:    getEnv("STORAGE_DIR", "/app/knowledge-uploads"),
		RAGServiceURL: getEnv("RAG_SERVICE_URL", "http://rag-service:8087"),
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
