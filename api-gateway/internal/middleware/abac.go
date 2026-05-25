package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// abacRule defines a simple attribute-based access control rule.
// In production, load from audit-service's abac_policies table.
type abacRule struct {
	resource string // path prefix
	action   string // GET | POST | PUT | DELETE | *
	roles    []string
	plans    []string // empty = any plan
}

// staticRules are compile-time defaults; the admin portal can extend these
// at runtime by loading policies from the audit-service DB.
var staticRules = []abacRule{
	// Analytics — admin and above only
	{resource: "/api/v1/analytics", action: "*", roles: []string{"admin", "super_admin"}},
	// Audit log — admin and super_admin only
	{resource: "/api/v1/audit", action: "*", roles: []string{"admin", "super_admin"}},
	// RAG ingestion — admin only (read is open to advocates)
	{resource: "/api/v1/rag/ingest", action: "POST", roles: []string{"admin", "super_admin"}},
	// OCR — advocates and above
	{resource: "/api/v1/ocr", action: "*", roles: []string{"advocate", "admin", "super_admin"}},
	// Workflow admin actions
	{resource: "/api/v1/workflows", action: "DELETE", roles: []string{"admin", "super_admin"}},
	// Notification broadcast
	{resource: "/api/v1/notifications/broadcast", action: "POST", roles: []string{"admin", "super_admin"}},
	// Knowledge ingestion
	{resource: "/api/v1/knowledge/jobs", action: "POST", roles: []string{"admin", "super_admin"}},
}

// ABAC returns a Gin middleware that enforces attribute-based access control.
// It runs AFTER JWTAuth so the claims are already in the context.
func ABAC(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("user_role")
		userRole, _ := role.(string)

		path := c.Request.URL.Path
		method := c.Request.Method

		for _, rule := range staticRules {
			if !strings.HasPrefix(path, rule.resource) {
				continue
			}
			if rule.action != "*" && !strings.EqualFold(rule.action, method) {
				continue
			}
			// This rule applies — check if user's role is allowed
			if !roleAllowed(userRole, rule.roles) {
				log.Warn("ABAC denied",
					zap.String("path", path),
					zap.String("method", method),
					zap.String("role", userRole),
					zap.Strings("required_roles", rule.roles),
				)
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error":      "access denied by policy",
					"path":       path,
					"request_id": c.GetString("request_id"),
				})
				return
			}
		}

		c.Next()
	}
}

func roleAllowed(userRole string, allowed []string) bool {
	for _, r := range allowed {
		if strings.EqualFold(r, userRole) {
			return true
		}
	}
	return false
}
