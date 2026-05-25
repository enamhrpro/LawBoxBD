package main

import (
	"database/sql"
	"fmt"
	"os"

	"document-service/internal/config"
	"document-service/internal/controller"
	"document-service/internal/pdf"
	"document-service/internal/repository"
	"document-service/internal/router"
	"document-service/internal/service"
	"document-service/internal/storage"
	"document-service/internal/tmpl"
	"document-service/internal/templates"
	"document-service/pkg/logger"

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

	// Template engine backed by embedded FS
	engine, err := tmpl.NewEngine(templates.FS)
	if err != nil {
		log.Fatal("template engine", zap.Error(err))
	}

	// Storage backend — local filesystem
	store, err := storage.NewLocalStore(cfg.StorageDir)
	if err != nil {
		log.Fatal("storage init", zap.Error(err))
	}

	// PDF generator (text stub; swap for chromedp/wkhtmltopdf in production)
	pdfGen := pdf.NewTextPDFGenerator()

	// Wire layers
	docRepo := repository.NewDocumentRepository(db)
	docSvc := service.NewDocumentService(docRepo, engine, store, pdfGen)

	docCtrl := controller.NewDocumentController(docSvc)
	tmplCtrl := controller.NewTemplateController()

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())

	router.Setup(r, cfg.JWTSecret, docCtrl, tmplCtrl)

	addr := ":" + cfg.ServerPort
	log.Info("document-service starting", zap.String("addr", addr), zap.String("env", cfg.AppEnv))
	if err := r.Run(addr); err != nil {
		log.Fatal("server", zap.Error(err))
	}
}
