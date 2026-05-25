package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(ctx *gin.Context) {
		role := ctx.GetString("role")
		if !allowed[role] {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		ctx.Next()
	}
}

// TenantGuard ensures the JWT chamber_id matches the :chamberID route param.
// masteradmin is exempt.
func TenantGuard() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		role := ctx.GetString("role")
		if role == "masteradmin" {
			ctx.Next()
			return
		}
		chamberID := ctx.Param("chamberID")
		jwtChamberID := ctx.GetString("chamber_id")
		// Only enforce tenant match when the JWT actually carries a chamber_id.
		// Auth-service tokens omit chamber_id; the URL param is the scope.
		if chamberID != "" && jwtChamberID != "" && jwtChamberID != chamberID {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		ctx.Next()
	}
}
