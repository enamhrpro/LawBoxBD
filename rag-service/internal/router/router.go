package router

import (
	"database/sql"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"rag-service/internal/config"
	"rag-service/internal/controller"
)

func Setup(cfg *config.Config, db *sql.DB, log *zap.Logger) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())

	ctrl := controller.New(cfg, db, log)

	r.GET("/health", ctrl.Health)

	v1 := r.Group("/api/v1/rag")
	{
		v1.POST("/ingest",   ctrl.Ingest)
		v1.POST("/retrieve", ctrl.Retrieve)
	}

	return r
}
