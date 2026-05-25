package router

import (
	"net/http"

	"case-service/internal/controller"
	"case-service/internal/middleware"
	jwtpkg "case-service/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func Setup(
	caseCtrl *controller.CaseController,
	hearingCtrl *controller.HearingController,
	jwtSvc jwtpkg.Service,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	api.Use(middleware.Authenticate(jwtSvc))
	{
		// ── Cases ─────────────────────────────────────────────────────────────
		cases := api.Group("/cases")
		{
			// Create — admin and advocate can open cases
			cases.POST("",
				middleware.RequireRole("masteradmin", "admin", "advocate"),
				caseCtrl.Create,
			)

			// List — all authenticated roles; client sees own chamber (enforced in controller)
			cases.GET("",
				middleware.RequireRole("masteradmin", "admin", "advocate", "clerk", "client", "accountant"),
				caseCtrl.List,
			)

			// Detail — all roles
			cases.GET("/:id",
				middleware.RequireRole("masteradmin", "admin", "advocate", "clerk", "client", "accountant"),
				caseCtrl.Get,
			)

			// Update — admin / advocate
			cases.PUT("/:id",
				middleware.RequireRole("masteradmin", "admin", "advocate"),
				caseCtrl.Update,
			)

			// Delete — admin only (hard delete, cascades hearings via FK)
			cases.DELETE("/:id",
				middleware.RequireRole("masteradmin", "admin"),
				caseCtrl.Delete,
			)

			// ── Hearings nested under a case ─────────────────────────────────
			cases.POST("/:case_id/hearings",
				middleware.RequireRole("masteradmin", "admin", "advocate", "clerk"),
				hearingCtrl.Schedule,
			)
		}

		// ── Hearings (standalone — for calendar / cause-list views) ──────────
		hearings := api.Group("/hearings")
		{
			// List with rich filtering (status, date range, upcoming, court)
			hearings.GET("",
				middleware.RequireRole("masteradmin", "admin", "advocate", "clerk", "client", "accountant"),
				hearingCtrl.List,
			)

			// Update hearing (reschedule, mark completed / adjourned)
			hearings.PUT("/:id",
				middleware.RequireRole("masteradmin", "admin", "advocate", "clerk"),
				hearingCtrl.Update,
			)

			// Delete hearing — admin only
			hearings.DELETE("/:id",
				middleware.RequireRole("masteradmin", "admin"),
				hearingCtrl.Delete,
			)
		}
	}

	return r
}
