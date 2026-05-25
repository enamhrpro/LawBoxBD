package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"api-gateway/internal/config"
)

// bucket is a fixed-window counter for a single client IP.
type bucket struct {
	mu        sync.Mutex
	count     int
	windowEnd time.Time
}

// RateLimiter enforces a per-IP request limit using a fixed sliding window.
// Windows are reset lazily on the first request after expiry.
// A background goroutine evicts stale buckets to prevent unbounded growth.
type RateLimiter struct {
	cfg     config.RateLimit
	buckets sync.Map
	stop    chan struct{}
	log     *zap.Logger
}

func NewRateLimiter(cfg config.RateLimit, log *zap.Logger) *RateLimiter {
	rl := &RateLimiter{cfg: cfg, stop: make(chan struct{}), log: log}
	go rl.cleanup()
	return rl
}

// Stop signals the background cleanup goroutine to exit.
func (rl *RateLimiter) Stop() { close(rl.stop) }

// Middleware returns a Gin handler that enforces the configured RPM per client IP.
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !rl.allow(ip) {
			rl.log.Warn("rate limit exceeded",
				zap.String("ip", ip),
				zap.String("request_id", c.GetString("request_id")),
			)
			c.Header("Retry-After", "60")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":      "rate limit exceeded — try again in 60 seconds",
				"request_id": c.GetString("request_id"),
			})
			return
		}
		c.Next()
	}
}

func (rl *RateLimiter) allow(ip string) bool {
	val, _ := rl.buckets.LoadOrStore(ip, &bucket{})
	b := val.(*bucket)

	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	if now.After(b.windowEnd) {
		b.count = 0
		b.windowEnd = now.Add(rl.cfg.Window)
	}

	if b.count >= rl.cfg.RequestsPerMinute {
		return false
	}
	b.count++
	return true
}

func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(rl.cfg.CleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-rl.stop:
			return
		case now := <-ticker.C:
			rl.buckets.Range(func(key, val any) bool {
				b := val.(*bucket)
				b.mu.Lock()
				expired := now.After(b.windowEnd)
				b.mu.Unlock()
				if expired {
					rl.buckets.Delete(key)
				}
				return true
			})
		}
	}
}
