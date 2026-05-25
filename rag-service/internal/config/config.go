package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	ServerPort      string
	AppEnv          string
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	DBSSLMode       string
	QdrantURL       string
	QdrantCollection string
	EmbeddingURL    string
	EmbeddingModel  string
	ChunkSize       int
	ChunkOverlap    int
	TopK            int
	ScoreThreshold  float64
	RerankEnabled   bool
}

func Load() (*Config, error) {
	qdrant := os.Getenv("QDRANT_URL")
	if qdrant == "" {
		return nil, fmt.Errorf("QDRANT_URL is required")
	}

	chunkSize, _ := strconv.Atoi(getEnv("CHUNK_SIZE", "1000"))
	chunkOverlap, _ := strconv.Atoi(getEnv("CHUNK_OVERLAP", "200"))
	topK, _ := strconv.Atoi(getEnv("TOP_K", "5"))
	threshold, _ := strconv.ParseFloat(getEnv("SCORE_THRESHOLD", "0.6"), 64)
	rerank := getEnv("RERANK_ENABLED", "true") == "true"

	return &Config{
		ServerPort:       getEnv("SERVER_PORT", "8087"),
		AppEnv:           getEnv("APP_ENV", "development"),
		DBHost:           getEnv("DB_HOST", "localhost"),
		DBPort:           getEnv("DB_PORT", "5432"),
		DBUser:           getEnv("DB_USER", "postgres"),
		DBPassword:       getEnv("DB_PASSWORD", "secret"),
		DBName:           getEnv("DB_NAME", "rag_db"),
		DBSSLMode:        getEnv("DB_SSLMODE", "disable"),
		QdrantURL:        qdrant,
		QdrantCollection: getEnv("QDRANT_COLLECTION", "legal_docs_labse"),
		EmbeddingURL:     getEnv("EMBEDDING_URL", "http://embedding-svc:8200"),
		EmbeddingModel:   getEnv("EMBEDDING_MODEL", "labse"),
		ChunkSize:        chunkSize,
		ChunkOverlap:     chunkOverlap,
		TopK:             topK,
		ScoreThreshold:   threshold,
		RerankEnabled:    rerank,
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
