package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"audit-service/internal/model"
	"audit-service/internal/service"
)

type Controller struct {
	svc *service.Service
	log *zap.Logger
}

func New(svc *service.Service, log *zap.Logger) *Controller {
	return &Controller{svc: svc, log: log}
}

func (c *Controller) Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok", "service": "audit-service"})
}

func (c *Controller) LogAudit(ctx *gin.Context) {
	var req model.LogAuditRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	entry, err := c.svc.LogAudit(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "audit log failed"})
		return
	}
	ctx.JSON(http.StatusCreated, entry)
}

func (c *Controller) QueryAudit(ctx *gin.Context) {
	var req model.AuditQueryRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := c.svc.QueryAudit(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}
	ctx.JSON(http.StatusOK, resp)
}

func (c *Controller) LogSecurityEvent(ctx *gin.Context) {
	var req model.LogSecurityEventRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ev, err := c.svc.LogSecurityEvent(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "security event log failed"})
		return
	}
	ctx.JSON(http.StatusCreated, ev)
}
