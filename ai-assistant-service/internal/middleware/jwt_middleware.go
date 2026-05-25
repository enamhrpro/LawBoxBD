package middleware

import (
	"net/http"
	"strings"

	pkgjwt "ai-assistant-service/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func JWTAuth(secret string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := ctx.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			return
		}
		claims, err := pkgjwt.ValidateToken(strings.TrimPrefix(header, "Bearer "), secret)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		ctx.Set("user_id", claims.UserID)
		ctx.Set("chamber_id", claims.ChamberID)
		ctx.Set("role", claims.Role)
		ctx.Next()
	}
}
