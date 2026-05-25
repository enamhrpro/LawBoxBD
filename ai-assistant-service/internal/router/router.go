package router

import (
	"ai-assistant-service/internal/controller"
	"ai-assistant-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine, jwtSecret string, ctrl *controller.AssistantController) {
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	api := r.Group("/api/v1")
	api.Use(middleware.JWTAuth(jwtSecret))

	// Legal Q&A — any authenticated user
	api.POST("/ask", ctrl.Ask)

	// Law search — any authenticated user
	api.POST("/search/laws", ctrl.SearchLaws)

	// Conversation management
	convs := api.Group("/conversations")
	{
		convs.GET("", ctrl.ListConversations)
		convs.GET("/:id", ctrl.GetConversation)
		convs.DELETE("/:id", ctrl.DeleteConversation)
	}
}
