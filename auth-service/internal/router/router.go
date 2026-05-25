package router

import (
	"net/http"

	"auth-service/internal/controller"
	"auth-service/internal/middleware"
	jwtpkg "auth-service/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func Setup(authCtrl *controller.AuthController, jwtSvc jwtpkg.Service) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authCtrl.Register)
			auth.POST("/login", authCtrl.Login)
			auth.GET("/profile", middleware.JWTAuth(jwtSvc), authCtrl.Profile)
			// Internal service-to-service endpoint — not exposed through the public API gateway
			auth.PATCH("/users/:id/chamber", authCtrl.SetUserChamber)
		}
	}

	return r
}
