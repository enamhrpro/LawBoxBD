package router

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"api-gateway/internal/config"
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
)

// Setup wires the Gin engine with all middleware and routes.
//
// Middleware chain (in order):
//   Recovery → RequestID → Logger → RateLimit
//     → (public) auth routes bypass JWT
//     → JWT → ABAC → MFA → AuditLogger → dynamic proxy
func Setup(
	cfg *config.Config,
	reg *proxy.Registry,
	limiter *middleware.RateLimiter,
	log *zap.Logger,
) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Global middleware applied to every route, including NoRoute handlers.
	r.Use(
		gin.Recovery(),
		middleware.RequestID(),
		middleware.Logger(log),
		limiter.Middleware(),
	)

	// Liveness probe — no auth required.
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"service":   "api-gateway",
			"providers": []string{"openai", "gemini", "claude"},
		})
	})

	// Public auth routes: login, register, refresh, password reset.
	// Registered explicitly so JWT is NOT required for these paths.
	r.Any("/api/v1/auth/*path", proxyTo(reg.Get("auth")))

	// Protected catch-all: JWT → ABAC → MFA → AuditLogger → dynamic proxy.
	// NoRoute receives the global middleware chain first, then the handlers below.
	r.NoRoute(
		middleware.JWTAuth(cfg.JWTSecret, log),
		middleware.ABAC(log),
		middleware.MFACheck(),
		middleware.AuditLogger(cfg.Upstream.Audit, log),
		func(c *gin.Context) {
			path := c.Request.URL.Path

			// Reject anything outside /api/v1/.
			if !strings.HasPrefix(path, "/api/v1/") {
				c.JSON(http.StatusNotFound, gin.H{
					"error":      "not found",
					"request_id": c.GetString("request_id"),
				})
				return
			}

			p := reg.Resolve(path)
			if p == nil {
				c.JSON(http.StatusNotFound, gin.H{
					"error":      "no upstream configured for this route",
					"request_id": c.GetString("request_id"),
				})
				return
			}
			p.ServeHTTP(c.Writer, c.Request)
		},
	)

	return r
}

// proxyTo returns a Gin handler that forwards the request to the given proxy.
func proxyTo(p interface{ ServeHTTP(http.ResponseWriter, *http.Request) }) gin.HandlerFunc {
	return func(c *gin.Context) {
		p.ServeHTTP(c.Writer, c.Request)
	}
}
