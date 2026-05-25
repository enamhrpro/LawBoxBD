package main

import (
	"database/sql"
	"fmt"
	"os"

	"ai-assistant-service/internal/config"
	"ai-assistant-service/internal/controller"
	"ai-assistant-service/internal/openai"
	"ai-assistant-service/internal/repository"
	"ai-assistant-service/internal/router"
	"ai-assistant-service/internal/service"
	"ai-assistant-service/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}

	log, err := logger.New(cfg.AppEnv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "logger:", err)
		os.Exit(1)
	}
	defer log.Sync() //nolint:errcheck

	db, err := sql.Open("postgres", cfg.DSN)
	if err != nil {
		log.Fatal("db open", zap.Error(err))
	}
	if err := db.Ping(); err != nil {
		log.Fatal("db ping", zap.Error(err))
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	defer db.Close()

	aiClient := openai.NewClient(cfg.OpenAIKey, cfg.OpenAIBaseURL, cfg.OpenAIModel)
	log.Info("OpenAI client ready", zap.String("model", aiClient.Model()))

	convRepo := repository.NewConversationRepository(db)
	msgRepo := repository.NewMessageRepository(db)

	svc := service.NewAssistantService(db, aiClient, convRepo, msgRepo)
	ctrl := controller.NewAssistantController(svc)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())

	router.Setup(r, cfg.JWTSecret, ctrl)

	addr := ":" + cfg.ServerPort
	log.Info("ai-assistant-service starting", zap.String("addr", addr), zap.String("model", cfg.OpenAIModel))
	if err := r.Run(addr); err != nil {
		log.Fatal("server", zap.Error(err))
	}
}
