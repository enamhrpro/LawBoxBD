package middleware

import (
	"net/http"
	"strings"

	jwtpkg "chamber-service/pkg/jwt"

	"github.com/gin-gonic/gin"
)

// Authenticate validates the Bearer token and injects user_id, user_role,
// and chamber_id into the Gin context.
func Authenticate(jwtSvc jwtpkg.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := ctx.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authorization header required (Bearer <token>)",
			})
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := jwtSvc.ValidateToken(tokenStr)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired token",
			})
			return
		}

		ctx.Set("user_id", claims.UserID)
		ctx.Set("user_role", claims.Role)
		ctx.Set("chamber_id", claims.ChamberID)
		ctx.Next()
	}
}
