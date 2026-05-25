package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// mfaProtectedPaths require MFA verification for high-security actions.
// The header X-MFA-Verified: true is set by the auth-service after TOTP verification.
var mfaProtectedPaths = []string{
	"/api/v1/audit",
	"/api/v1/analytics/export",
	"/api/v1/knowledge/jobs",
}

// MFACheck validates that high-security endpoints have been MFA-verified.
// The auth-service sets X-MFA-Verified after successful TOTP/SMS verification.
// This middleware reads that claim from the JWT or a forwarded header.
func MFACheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		requiresMFA := false
		for _, p := range mfaProtectedPaths {
			if strings.HasPrefix(path, p) {
				requiresMFA = true
				break
			}
		}

		if !requiresMFA {
			c.Next()
			return
		}

		// Check MFA claim from JWT (set by auth-service in the JWT payload)
		mfaVerified, _ := c.Get("mfa_verified")
		if verified, ok := mfaVerified.(bool); ok && verified {
			c.Next()
			return
		}

		// Also accept the MFA header (for service-to-service internal calls)
		if c.GetHeader("X-MFA-Verified") == "true" {
			c.Next()
			return
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error":      "MFA verification required for this resource",
			"mfa_required": true,
			"request_id": c.GetString("request_id"),
		})
	}
}
