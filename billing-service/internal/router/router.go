package router

import (
	"net/http"

	"billing-service/internal/controller"
	"billing-service/internal/middleware"
	jwtpkg "billing-service/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func Setup(
	invoiceCtrl *controller.InvoiceController,
	subCtrl *controller.SubscriptionController,
	webhookCtrl *controller.WebhookController,
	platformCtrl *controller.PlatformController,
	planCtrl *controller.PlanFeatureController,
	jwtSvc jwtpkg.Service,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok", "currency": "BDT"})
	})

	// ── Stripe webhook — no JWT auth (Stripe signs its own payload) ─────────
	r.POST("/api/v1/webhooks/stripe", webhookCtrl.Stripe)

	// ── Internal service-to-service endpoints (no JWT, Docker-network only) ──
	r.POST("/api/internal/subscriptions/trial", subCtrl.CreateTrial)

	// ── Authenticated routes ─────────────────────────────────────────────────
	api := r.Group("/api/v1")
	api.Use(middleware.Authenticate(jwtSvc))
	{
		// ── Invoices ─────────────────────────────────────────────────────────
		invoices := api.Group("/invoices")
		{
			invoices.POST("",
				middleware.RequireRole("masteradmin", "admin", "advocate", "accountant"),
				invoiceCtrl.Create,
			)

			// Stats — before :id to avoid route collision
			invoices.GET("/stats",
				middleware.RequireRole("masteradmin", "admin", "accountant"),
				invoiceCtrl.Stats,
			)

			invoices.GET("",
				middleware.RequireRole("masteradmin", "admin", "advocate", "clerk", "client", "accountant"),
				invoiceCtrl.List,
			)

			invoices.GET("/:id",
				middleware.RequireRole("masteradmin", "admin", "advocate", "clerk", "client", "accountant"),
				invoiceCtrl.Get,
			)

			invoices.PUT("/:id",
				middleware.RequireRole("masteradmin", "admin", "accountant"),
				invoiceCtrl.Update,
			)

			// Record a payment (partial or full)
			invoices.POST("/:id/pay",
				middleware.RequireRole("masteradmin", "admin", "accountant"),
				invoiceCtrl.RecordPayment,
			)

			invoices.DELETE("/:id",
				middleware.RequireRole("masteradmin", "admin", "accountant"),
				invoiceCtrl.Delete,
			)
		}

		// ── Subscriptions ─────────────────────────────────────────────────────
		subs := api.Group("/subscriptions")
		{
			subs.POST("",
				middleware.RequireRole("masteradmin", "admin"),
				subCtrl.Create,
			)

			subs.GET("",
				middleware.RequireRole("masteradmin", "admin"),
				subCtrl.List,
			)

			// Get active subscription for the caller's chamber (all roles)
			subs.GET("/chamber",
				middleware.RequireRole("masteradmin", "admin", "advocate", "clerk", "client", "accountant"),
				subCtrl.GetByChamber,
			)

			subs.GET("/:id",
				middleware.RequireRole("masteradmin", "admin"),
				subCtrl.Get,
			)

			subs.POST("/:id/renew",
				middleware.RequireRole("masteradmin", "admin"),
				subCtrl.Renew,
			)

			subs.POST("/:id/cancel",
				middleware.RequireRole("masteradmin", "admin"),
				subCtrl.Cancel,
			)
		}

		// ── Plan features — read: all authenticated; write: masteradmin ─────
		plans := api.Group("/plans")
		{
			plans.GET("",
				middleware.RequireRole("masteradmin", "admin", "advocate", "clerk", "client", "accountant"),
				planCtrl.GetAll,
			)
			plans.GET("/:plan",
				middleware.RequireRole("masteradmin", "admin", "advocate", "clerk", "client", "accountant"),
				planCtrl.GetByPlan,
			)
			plans.PUT("/:plan",
				middleware.RequireRole("masteradmin"),
				planCtrl.Update,
			)
		}

		// ── Platform financials (masteradmin only) ────────────────────────
		platform := api.Group("/platform")
		platform.Use(middleware.RequireRole("masteradmin"))
		{
			platform.GET("/summary",        platformCtrl.Summary)
			platform.GET("/statement",      platformCtrl.Statement)
			platform.POST("/entries",       platformCtrl.Create)
			platform.GET("/entries",        platformCtrl.List)
			platform.GET("/entries/:id",    platformCtrl.Get)
			platform.PUT("/entries/:id",    platformCtrl.Update)
			platform.DELETE("/entries/:id", platformCtrl.Delete)
		}
	}

	return r
}
