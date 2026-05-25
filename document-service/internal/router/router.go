package router

import (
	"document-service/internal/controller"
	"document-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(
	r *gin.Engine,
	jwtSecret string,
	docCtrl *controller.DocumentController,
	tmplCtrl *controller.TemplateController,
) {
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	api := r.Group("/api/v1")
	api.Use(middleware.JWTAuth(jwtSecret))

	// Template catalogue — read-only, any authenticated user
	tmpl := api.Group("/templates")
	{
		tmpl.GET("", tmplCtrl.List)
		tmpl.GET("/:name", tmplCtrl.GetByName)
	}

	// Documents — scoped to a chamber
	docs := api.Group("/chambers/:chamberID/documents")
	docs.Use(middleware.TenantGuard())
	{
		docs.GET("", docCtrl.List)
		docs.POST("/generate", middleware.RequireRole("masteradmin", "admin", "advocate"), docCtrl.Generate)
		docs.POST("/upload", middleware.RequireRole("masteradmin", "admin", "advocate", "clerk", "accountant"), docCtrl.Upload)

		docs.GET("/:id", docCtrl.GetByID)
		docs.GET("/:id/download", docCtrl.Download)
		docs.GET("/:id/pdf", docCtrl.DownloadPDF)
		docs.DELETE("/:id", middleware.RequireRole("masteradmin", "admin"), docCtrl.Delete)
	}
}
