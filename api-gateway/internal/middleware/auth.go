package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	jwtpkg "api-gateway/pkg/jwt"
)

// JWTAuth validates Bearer tokens on all routes except the public prefixes below.
// On success it injects X-User-ID, X-User-Role, and X-Chamber-ID into the
// upstream request so downstream services don't have to re-validate.
func JWTAuth(secret string, log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			abort(c, http.StatusUnauthorized, "authorization header required (Bearer <token>)")
			return
		}

		claims, err := jwtpkg.ValidateToken(strings.TrimPrefix(header, "Bearer "), secret)
		if err != nil {
			log.Debug("jwt validation failed",
				zap.String("request_id", c.GetString("request_id")),
				zap.String("ip", c.ClientIP()),
				zap.Error(err),
			)
			abort(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		// Propagate identity to upstream services as trusted headers.
		c.Request.Header.Set("X-User-ID", claims.UserID)
		c.Request.Header.Set("X-User-Role", claims.Role)
		c.Request.Header.Set("X-Chamber-ID", claims.ChamberID)

		// Store in context for other middleware (e.g. audit logging).
		c.Set("user_id", claims.UserID)
		c.Set("user_role", claims.Role)
		c.Set("chamber_id", claims.ChamberID)

		c.Next()
	}
}

func abort(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{
		"error":      msg,
		"request_id": c.GetString("request_id"),
	})
}
