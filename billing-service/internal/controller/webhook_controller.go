package controller

import (
	"io"
	"net/http"

	"billing-service/internal/payment"
	"billing-service/internal/repository"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// WebhookController handles inbound provider webhooks (Stripe, etc.).
// Each webhook verifies its signature before processing to prevent replay attacks.
type WebhookController struct {
	stripe      payment.Provider
	paymentRepo repository.PaymentRepository
	logger      *zap.Logger
}

func NewWebhookController(stripe payment.Provider, pr repository.PaymentRepository, logger *zap.Logger) *WebhookController {
	return &WebhookController{stripe: stripe, paymentRepo: pr, logger: logger}
}

// POST /api/v1/webhooks/stripe
func (c *WebhookController) Stripe(ctx *gin.Context) {
	payload, err := io.ReadAll(io.LimitReader(ctx.Request.Body, 1<<20)) // 1 MB cap
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to read body"})
		return
	}

	sig := ctx.GetHeader("Stripe-Signature")
	event, err := c.stripe.VerifyWebhook(payload, sig)
	if err != nil {
		c.logger.Warn("stripe webhook verify failed", zap.Error(err))
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid webhook signature"})
		return
	}

	c.logger.Info("stripe webhook received", zap.String("type", event.Type), zap.String("intent_id", event.IntentID))

	switch event.Type {
	case "payment_intent.succeeded":
		c.handleIntentSucceeded(ctx, event)
	case "payment_intent.payment_failed":
		c.handleIntentFailed(ctx, event)
	default:
		// Return 200 for unhandled event types so Stripe stops retrying
		ctx.JSON(http.StatusOK, gin.H{"received": true, "handled": false})
	}
}

func (c *WebhookController) handleIntentSucceeded(ctx *gin.Context, event *payment.WebhookEvent) {
	p, err := c.paymentRepo.FindByIntentID(ctx.Request.Context(), event.IntentID)
	if err != nil || p == nil {
		c.logger.Warn("stripe succeeded: payment not found", zap.String("intent_id", event.IntentID))
		ctx.JSON(http.StatusOK, gin.H{"received": true})
		return
	}

	if err := c.paymentRepo.UpdateStatus(ctx.Request.Context(), p.ID, "completed"); err != nil {
		c.logger.Error("stripe succeeded: update status failed", zap.Error(err))
	}

	ctx.JSON(http.StatusOK, gin.H{"received": true})
}

func (c *WebhookController) handleIntentFailed(ctx *gin.Context, event *payment.WebhookEvent) {
	p, err := c.paymentRepo.FindByIntentID(ctx.Request.Context(), event.IntentID)
	if err != nil || p == nil {
		c.logger.Warn("stripe failed: payment not found", zap.String("intent_id", event.IntentID))
		ctx.JSON(http.StatusOK, gin.H{"received": true})
		return
	}

	if err := c.paymentRepo.UpdateStatus(ctx.Request.Context(), p.ID, "failed"); err != nil {
		c.logger.Error("stripe failed: update status failed", zap.Error(err))
	}

	ctx.JSON(http.StatusOK, gin.H{"received": true})
}
