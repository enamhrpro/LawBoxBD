package config

import (
	"fmt"
	"os"
)

type Config struct {
	ServerPort string
	AppEnv     string
	DSN        string
	JWTSecret  string
	StorageDir string
}

func Load() (*Config, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "secret"),
		getEnv("DB_NAME", "document_db"),
		getEnv("DB_SSLMODE", "disable"),
	)

	return &Config{
		ServerPort: getEnv("SERVER_PORT", "8084"),
		AppEnv:     getEnv("APP_ENV", "development"),
		DSN:        dsn,
		JWTSecret:  secret,
		StorageDir: getEnv("STORAGE_DIR", "./uploads"),
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
