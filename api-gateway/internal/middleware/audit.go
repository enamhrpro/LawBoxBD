package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuditLogger sends an audit event to the audit-service for every
// state-mutating request (POST, PUT, PATCH, DELETE).
func AuditLogger(auditServiceURL string, log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		// Only audit mutating requests
		if method == http.MethodGet || method == http.MethodOptions || method == http.MethodHead {
			c.Next()
			return
		}

		// Run the actual handler first
		c.Next()

		// After response, fire audit event asynchronously
		actorID, _ := c.Get("user_id")
		actorEmail, _ := c.Get("user_email")
		actorRole, _ := c.Get("user_role")
		chamberID, _ := c.Get("chamber_id")
		requestID := c.GetString("request_id")

		status := "success"
		if c.Writer.Status() >= 400 {
			status = "failure"
		}
		if c.Writer.Status() == 403 {
			status = "denied"
		}

		// Determine service from path
		service := resolveServiceFromPath(c.Request.URL.Path)
		action := method + ":" + c.Request.URL.Path

		statusCode := c.Writer.Status()
		go sendAuditEvent(auditServiceURL, map[string]interface{}{
			"actor_id":      actorID,
			"actor_email":   actorEmail,
			"actor_role":    actorRole,
			"actor_ip":      c.ClientIP(),
			"chamber_id":    chamberID,
			"action":        action,
			"resource_type": service,
			"request_id":    requestID,
			"service":       service,
			"method":        method,
			"path":          c.Request.URL.Path,
			"status":        status,
			"status_code":   statusCode,
		}, log)
	}
}

func sendAuditEvent(url string, payload map[string]interface{}, log *zap.Logger) {
	if url == "" {
		return
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(url+"/api/v1/audit/log", "application/json", bytes.NewReader(b))
	if err != nil {
		log.Error("audit event send failed", zap.Error(err))
		return
	}
	defer resp.Body.Close()
}

func resolveServiceFromPath(path string) string {
	switch {
	case len(path) > 12 && path[8:12] == "auth":
		return "auth"
	case len(path) > 16 && path[8:16] == "chambers":
		return "chamber"
	case len(path) > 14 && path[8:14] == "cases":
		return "case"
	default:
		return "gateway"
	}
}
