package controller

import (
	"errors"
	"net/http"

	"billing-service/internal/model"
	"billing-service/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type SubscriptionController struct {
	svc    service.SubscriptionService
	logger *zap.Logger
}

func NewSubscriptionController(svc service.SubscriptionService, logger *zap.Logger) *SubscriptionController {
	return &SubscriptionController{svc: svc, logger: logger}
}

// POST /api/v1/subscriptions
func (c *SubscriptionController) Create(ctx *gin.Context) {
	var req model.CreateSubscriptionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sub, err := c.svc.Create(ctx.Request.Context(), ctx.GetString("user_id"), &req)
	if err != nil {
		if errors.Is(err, service.ErrActivePlanExists) {
			ctx.JSON(http.StatusConflict, gin.H{"error": "chamber already has an active subscription"})
			return
		}
		c.logger.Error("create subscription", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusCreated, sub)
}

// GET /api/v1/subscriptions
func (c *SubscriptionController) List(ctx *gin.Context) {
	var f model.SubscriptionFilter
	if err := ctx.ShouldBindQuery(&f); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if ctx.GetString("user_role") != "masteradmin" {
		f.ChamberID = ctx.GetString("chamber_id")
	}

	subs, total, err := c.svc.List(ctx.Request.Context(), &f)
	if err != nil {
		c.logger.Error("list subscriptions", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, model.PagedResponse{Data: subs, Total: total, Page: f.Page, Limit: f.Limit})
}

// GET /api/v1/subscriptions/chamber  — active subscription for the caller's chamber
func (c *SubscriptionController) GetByChamber(ctx *gin.Context) {
	sub, err := c.svc.GetByChamber(ctx.Request.Context(), ctx.GetString("chamber_id"))
	if err != nil {
		if errors.Is(err, service.ErrSubscriptionNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "no active subscription found"})
			return
		}
		c.logger.Error("get subscription by chamber", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, sub)
}

// GET /api/v1/subscriptions/:id
func (c *SubscriptionController) Get(ctx *gin.Context) {
	sub, err := c.svc.GetByID(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		if errors.Is(err, service.ErrSubscriptionNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
			return
		}
		c.logger.Error("get subscription", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, sub)
}

// POST /api/v1/subscriptions/:id/renew
func (c *SubscriptionController) Renew(ctx *gin.Context) {
	var req model.RenewSubscriptionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sp, err := c.svc.Renew(
		ctx.Request.Context(),
		ctx.Param("id"),
		ctx.GetString("chamber_id"),
		ctx.GetString("user_id"),
		&req,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrSubscriptionNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		case errors.Is(err, service.ErrAlreadyCancelled):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": "subscription is cancelled"})
		default:
			c.logger.Error("renew subscription", zap.Error(err))
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	ctx.JSON(http.StatusOK, sp)
}

// POST /api/internal/subscriptions/trial  — internal: called by chamber-service on setup
func (c *SubscriptionController) CreateTrial(ctx *gin.Context) {
	var body struct {
		ChamberID string `json:"chamber_id" binding:"required"`
		TrialDays int    `json:"trial_days"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sub, err := c.svc.CreateTrial(ctx.Request.Context(), body.ChamberID, body.TrialDays)
	if err != nil {
		c.logger.Error("create trial subscription", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusCreated, sub)
}

// POST /api/v1/subscriptions/:id/cancel
func (c *SubscriptionController) Cancel(ctx *gin.Context) {
	err := c.svc.Cancel(ctx.Request.Context(), ctx.Param("id"), ctx.GetString("chamber_id"))
	if err != nil {
		switch {
		case errors.Is(err, service.ErrSubscriptionNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		case errors.Is(err, service.ErrAlreadyCancelled):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": "subscription is already cancelled"})
		default:
			c.logger.Error("cancel subscription", zap.Error(err))
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "subscription cancelled"})
}
