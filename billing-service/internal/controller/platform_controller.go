package controller

import (
	"errors"
	"net/http"

	"billing-service/internal/model"
	"billing-service/internal/repository"
	"billing-service/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type PlatformController struct {
	svc    service.PlatformService
	logger *zap.Logger
}

func NewPlatformController(svc service.PlatformService, logger *zap.Logger) *PlatformController {
	return &PlatformController{svc: svc, logger: logger}
}

// POST /api/v1/platform/entries
func (c *PlatformController) Create(ctx *gin.Context) {
	var req model.CreatePlatformEntryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	entry, err := c.svc.Create(ctx.Request.Context(), &req, ctx.GetString("user_id"))
	if err != nil {
		c.logger.Error("create platform entry", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, entry)
}

// GET /api/v1/platform/entries
func (c *PlatformController) List(ctx *gin.Context) {
	var f model.PlatformEntryFilter
	if err := ctx.ShouldBindQuery(&f); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	entries, total, err := c.svc.List(ctx.Request.Context(), &f)
	if err != nil {
		c.logger.Error("list platform entries", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	if entries == nil {
		entries = []*model.PlatformEntry{}
	}
	ctx.JSON(http.StatusOK, model.PagedResponse{Data: entries, Total: total, Page: f.Page, Limit: f.Limit})
}

// GET /api/v1/platform/entries/:id
func (c *PlatformController) Get(ctx *gin.Context) {
	entry, err := c.svc.Get(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		if errors.Is(err, repository.ErrPlatformEntryNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "entry not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, entry)
}

// PUT /api/v1/platform/entries/:id
func (c *PlatformController) Update(ctx *gin.Context) {
	var req model.UpdatePlatformEntryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	entry, err := c.svc.Update(ctx.Request.Context(), ctx.Param("id"), &req)
	if err != nil {
		if errors.Is(err, repository.ErrPlatformEntryNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "entry not found"})
			return
		}
		c.logger.Error("update platform entry", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, entry)
}

// DELETE /api/v1/platform/entries/:id
func (c *PlatformController) Delete(ctx *gin.Context) {
	err := c.svc.Delete(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		if errors.Is(err, repository.ErrPlatformEntryNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "entry not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// GET /api/v1/platform/summary?date_from=2024-01-01&date_to=2024-12-31
func (c *PlatformController) Summary(ctx *gin.Context) {
	summary, err := c.svc.Summary(ctx.Request.Context(), ctx.Query("date_from"), ctx.Query("date_to"))
	if err != nil {
		c.logger.Error("platform summary", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, summary)
}

// GET /api/v1/platform/statement?date_from=&date_to=&group_by=monthly|quarterly|yearly
func (c *PlatformController) Statement(ctx *gin.Context) {
	groupBy := ctx.DefaultQuery("group_by", "monthly")
	lines, err := c.svc.Statement(ctx.Request.Context(), ctx.Query("date_from"), ctx.Query("date_to"), groupBy)
	if err != nil {
		c.logger.Error("platform statement", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	if lines == nil {
		lines = []*model.StatementLine{}
	}
	ctx.JSON(http.StatusOK, gin.H{"data": lines, "group_by": groupBy})
}
