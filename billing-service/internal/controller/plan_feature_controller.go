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

type PlanFeatureController struct {
	svc service.PlanFeatureService
	log *zap.Logger
}

func NewPlanFeatureController(svc service.PlanFeatureService, log *zap.Logger) *PlanFeatureController {
	return &PlanFeatureController{svc: svc, log: log}
}

// GET /api/v1/plans
func (c *PlanFeatureController) GetAll(ctx *gin.Context) {
	features, err := c.svc.GetAll(ctx.Request.Context())
	if err != nil {
		c.log.Error("plan feature list failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load plan features"})
		return
	}
	ctx.JSON(http.StatusOK, features)
}

// GET /api/v1/plans/:plan
func (c *PlanFeatureController) GetByPlan(ctx *gin.Context) {
	plan := ctx.Param("plan")
	feature, err := c.svc.GetByPlan(ctx.Request.Context(), plan)
	if err != nil {
		if errors.Is(err, repository.ErrPlanFeatureNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "plan not found"})
			return
		}
		c.log.Error("plan feature get failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load plan feature"})
		return
	}
	ctx.JSON(http.StatusOK, feature)
}

// PUT /api/v1/plans/:plan  (masteradmin only)
func (c *PlanFeatureController) Update(ctx *gin.Context) {
	plan := ctx.Param("plan")

	var req model.UpdatePlanFeatureRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := c.svc.Update(ctx.Request.Context(), plan, &req)
	if err != nil {
		if errors.Is(err, repository.ErrPlanFeatureNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "plan not found"})
			return
		}
		c.log.Error("plan feature update failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update plan feature"})
		return
	}
	ctx.JSON(http.StatusOK, updated)
}
