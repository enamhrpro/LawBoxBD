package router

import (
	"net/http"

	"chamber-service/internal/controller"
	"chamber-service/internal/middleware"
	jwtpkg "chamber-service/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func Setup(
	chamberCtrl *controller.ChamberController,
	userCtrl *controller.UserController,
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
		// ── Chambers ──────────────────────────────────────────────────────────
		chambers := api.Group("/chambers")
		{
			// Self-service: any authenticated user can set up their own first chamber
			chambers.POST("/setup", chamberCtrl.Setup)

			// Only masteradmin can create chambers
			chambers.POST("",
				middleware.RequireRole("masteradmin"),
				chamberCtrl.Create,
			)
			// masteradmin sees all; other roles see only their own chamber
			chambers.GET("", chamberCtrl.List)

			// masteradmin or admin of that chamber
			chambers.GET("/:id",
				middleware.TenantGuard(),
				middleware.RequireRole("masteradmin", "admin"),
				chamberCtrl.Get,
			)
			chambers.PUT("/:id",
				middleware.TenantGuard(),
				middleware.RequireRole("masteradmin", "admin"),
				chamberCtrl.Update,
			)

			// Only masteradmin can hard-delete a chamber
			chambers.DELETE("/:id",
				middleware.RequireRole("masteradmin"),
				chamberCtrl.Delete,
			)

			// ── Users within a chamber ─────────────────────────────────────
			users := chambers.Group("/:id/users")
			users.Use(middleware.TenantGuard())
			{
				// Add user — admin only
				users.POST("",
					middleware.RequireRole("masteradmin", "admin"),
					userCtrl.Add,
				)

				// List users — admin, advocate, clerk can see the roster
				users.GET("",
					middleware.RequireRole("masteradmin", "admin", "advocate", "clerk"),
					userCtrl.List,
				)

				// Get single user — admin / advocate / clerk, or the user themselves
				users.GET("/:user_id",
					middleware.RequireRole("masteradmin", "admin", "advocate", "clerk"),
					middleware.SelfOrAdmin(),
					userCtrl.Get,
				)

				// Update user — admin, or the user updating their own record
				users.PUT("/:user_id",
					middleware.SelfOrAdmin(),
					userCtrl.Update,
				)

				// Remove user — admin only
				users.DELETE("/:user_id",
					middleware.RequireRole("masteradmin", "admin"),
					userCtrl.Remove,
				)
			}
		}
	}

	return r
}
