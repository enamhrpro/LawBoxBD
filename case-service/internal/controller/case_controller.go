package controller

import (
	"errors"
	"net/http"

	"case-service/internal/model"
	"case-service/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CaseController struct {
	svc    service.CaseService
	logger *zap.Logger
}

func NewCaseController(svc service.CaseService, logger *zap.Logger) *CaseController {
	return &CaseController{svc: svc, logger: logger}
}

// POST /api/v1/cases
func (c *CaseController) Create(ctx *gin.Context) {
	var req model.CreateCaseRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cas, err := c.svc.Create(
		ctx.Request.Context(),
		ctx.GetString("chamber_id"),
		ctx.GetString("user_id"),
		&req,
	)
	if err != nil {
		c.logger.Error("create case", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusCreated, cas)
}

// GET /api/v1/cases/:id
func (c *CaseController) Get(ctx *gin.Context) {
	chamberID := ctx.GetString("chamber_id")
	if ctx.GetString("user_role") == "masteradmin" {
		chamberID = "" // bypass tenant filter
	}

	detail, err := c.svc.GetByID(ctx.Request.Context(), ctx.Param("id"), chamberID)
	if err != nil {
		if errors.Is(err, service.ErrCaseNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "case not found"})
			return
		}
		c.logger.Error("get case", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, detail)
}

// GET /api/v1/cases?status=active&type=Civil&priority=high&search=foo&date_from=2024-01-01&page=1&limit=20
func (c *CaseController) List(ctx *gin.Context) {
	var f model.CaseFilter
	if err := ctx.ShouldBindQuery(&f); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Enforce tenant isolation; masteradmin may supply their own chamber_id or see all
	if ctx.GetString("user_role") != "masteradmin" {
		f.ChamberID = ctx.GetString("chamber_id")
	}

	cases, total, err := c.svc.List(ctx.Request.Context(), &f)
	if err != nil {
		c.logger.Error("list cases", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, model.PagedResponse{Data: cases, Total: total, Page: f.Page, Limit: f.Limit})
}

// PUT /api/v1/cases/:id
func (c *CaseController) Update(ctx *gin.Context) {
	var req model.UpdateCaseRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cas, err := c.svc.Update(ctx.Request.Context(), ctx.Param("id"), ctx.GetString("chamber_id"), &req)
	if err != nil {
		if errors.Is(err, service.ErrCaseNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "case not found"})
			return
		}
		c.logger.Error("update case", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, cas)
}

// DELETE /api/v1/cases/:id
func (c *CaseController) Delete(ctx *gin.Context) {
	err := c.svc.Delete(ctx.Request.Context(), ctx.Param("id"), ctx.GetString("chamber_id"))
	if err != nil {
		if errors.Is(err, service.ErrCaseNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "case not found"})
			return
		}
		c.logger.Error("delete case", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "case deleted"})
}
