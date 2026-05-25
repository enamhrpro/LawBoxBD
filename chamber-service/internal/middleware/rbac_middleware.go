package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireRole aborts with 403 if the caller's role is not in the allowed list.
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(ctx *gin.Context) {
		role, _ := ctx.Get("user_role")
		if _, ok := allowed[role.(string)]; !ok {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "insufficient permissions",
			})
			return
		}
		ctx.Next()
	}
}

// TenantGuard ensures the caller can only access resources in their own
// chamber. masteradmin bypasses this check.
func TenantGuard() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		role, _ := ctx.Get("user_role")
		if role.(string) == "masteradmin" {
			ctx.Next()
			return
		}

		callerChamberID, _ := ctx.Get("chamber_id")
		paramChamberID := ctx.Param("chamber_id")

		// For routes that use :id instead of :chamber_id (e.g. GET /chambers/:id)
		if paramChamberID == "" {
			paramChamberID = ctx.Param("id")
		}

		if paramChamberID != "" && callerChamberID.(string) != paramChamberID {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "access denied to this chamber",
			})
			return
		}
		ctx.Next()
	}
}

// SelfOrAdmin allows the action if the caller is an admin in their chamber
// OR is acting on their own user record.
func SelfOrAdmin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		role, _ := ctx.Get("user_role")
		callerID, _ := ctx.Get("user_id")
		targetID := ctx.Param("user_id")

		r := role.(string)
		if r == "masteradmin" || r == "admin" || callerID.(string) == targetID {
			ctx.Next()
			return
		}

		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": "insufficient permissions",
		})
	}
}
