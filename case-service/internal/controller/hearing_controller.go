package controller

import (
	"errors"
	"net/http"

	"case-service/internal/model"
	"case-service/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type HearingController struct {
	svc    service.HearingService
	logger *zap.Logger
}

func NewHearingController(svc service.HearingService, logger *zap.Logger) *HearingController {
	return &HearingController{svc: svc, logger: logger}
}

// POST /api/v1/cases/:case_id/hearings
func (c *HearingController) Schedule(ctx *gin.Context) {
	var req model.CreateHearingRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hearing, err := c.svc.Schedule(
		ctx.Request.Context(),
		ctx.Param("case_id"),
		ctx.GetString("chamber_id"),
		ctx.GetString("user_id"),
		&req,
	)
	if err != nil {
		if errors.Is(err, service.ErrCaseNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "case not found"})
			return
		}
		c.logger.Error("schedule hearing", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusCreated, hearing)
}

// GET /api/v1/hearings?case_id=x&status=scheduled&upcoming=true&date_from=2024-01-01&page=1
func (c *HearingController) List(ctx *gin.Context) {
	var f model.HearingFilter
	if err := ctx.ShouldBindQuery(&f); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if ctx.GetString("user_role") != "masteradmin" {
		f.ChamberID = ctx.GetString("chamber_id")
	}

	hearings, total, err := c.svc.List(ctx.Request.Context(), &f)
	if err != nil {
		c.logger.Error("list hearings", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, model.PagedResponse{Data: hearings, Total: total, Page: f.Page, Limit: f.Limit})
}

// PUT /api/v1/hearings/:id
func (c *HearingController) Update(ctx *gin.Context) {
	var req model.UpdateHearingRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hearing, err := c.svc.Update(ctx.Request.Context(), ctx.Param("id"), ctx.GetString("chamber_id"), &req)
	if err != nil {
		if errors.Is(err, service.ErrHearingNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "hearing not found"})
			return
		}
		c.logger.Error("update hearing", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, hearing)
}

// DELETE /api/v1/hearings/:id
func (c *HearingController) Delete(ctx *gin.Context) {
	err := c.svc.Delete(ctx.Request.Context(), ctx.Param("id"), ctx.GetString("chamber_id"))
	if err != nil {
		if errors.Is(err, service.ErrHearingNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "hearing not found"})
			return
		}
		c.logger.Error("delete hearing", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "hearing deleted"})
}
