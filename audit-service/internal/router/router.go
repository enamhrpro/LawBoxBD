package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"audit-service/internal/config"
	"audit-service/internal/controller"
)

func Setup(cfg *config.Config, ctrl *controller.Controller, log *zap.Logger) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/health", ctrl.Health)

	v1 := r.Group("/api/v1/audit")
	{
		v1.POST("/log",      ctrl.LogAudit)
		v1.GET("/log",       ctrl.QueryAudit)
		v1.POST("/security", ctrl.LogSecurityEvent)
	}
	return r
}
