package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"knowledge-service/internal/config"
	"knowledge-service/internal/controller"
	"knowledge-service/internal/middleware"
)

func Setup(cfg *config.Config, ctrl *controller.Controller, log *zap.Logger) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery(), middleware.Logger(log))
	r.MaxMultipartMemory = 64 << 20 // 64 MB

	r.GET("/health", ctrl.Health)

	v1 := r.Group("/api/v1")
	{
		docs := v1.Group("/knowledge/documents")
		{
			docs.POST("", ctrl.CreateDocument)
			docs.POST("/upload", ctrl.UploadDocument)
			docs.GET("", ctrl.ListDocuments)
			docs.GET("/:id", ctrl.GetDocument)
		}

		jobs := v1.Group("/knowledge/jobs")
		{
			jobs.POST("", ctrl.SubmitIngestionJob)
			jobs.GET("/:id", ctrl.GetIngestionJob)
		}
	}

	return r
}
