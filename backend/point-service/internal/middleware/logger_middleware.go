// Package middleware — structured request logging and IP rate limiting.
package middleware

import (
	"log/slog"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maimelali/point-service/internal/models"
)

// RequestLoggerMiddleware logs every HTTP request with method, path, status, latency, and IP.
// Injects a unique X-Request-ID header for distributed tracing.
func RequestLoggerMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		logFn := logger.InfoContext
		if status >= 500 {
			logFn = logger.ErrorContext
		} else if status >= 400 {
			logFn = logger.WarnContext
		}
		logFn(c.Request.Context(), "http request",
			slog.String("request_id", requestID),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", status),
			slog.Duration("latency", latency),
			slog.String("ip", c.ClientIP()),
			slog.String("user_agent", c.Request.UserAgent()),
		)
	}
}

// RateLimitMiddleware enforces a sliding-window rate limit per client IP.
// Returns HTTP 429 with a standard error envelope when the limit is exceeded.
func RateLimitMiddleware(maxRequests int, window time.Duration) gin.HandlerFunc {
	limiter := newIPRateLimiter(maxRequests, window)
	return func(c *gin.Context) {
		if !limiter.Allow(c.ClientIP()) {
			c.AbortWithStatusJSON(429, models.NewError(
				"Terlalu banyak permintaan. Coba lagi dalam beberapa saat.",
				models.ErrCodeRateLimit,
			))
			return
		}
		c.Next()
	}
}

// ── In-memory sliding-window IP rate limiter ──────────────────────────────────

type ipRateLimiter struct {
	mu          sync.Mutex
	maxRequests int
	window      time.Duration
	counters    map[string]*ipCounter
}

type ipCounter struct {
	count     int
	windowEnd time.Time
}

func newIPRateLimiter(max int, window time.Duration) *ipRateLimiter {
	return &ipRateLimiter{maxRequests: max, window: window, counters: make(map[string]*ipCounter)}
}

// Allow returns true if the IP is within quota, false if rate-limited.
func (r *ipRateLimiter) Allow(ip string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	c, ok := r.counters[ip]
	if !ok || now.After(c.windowEnd) {
		r.counters[ip] = &ipCounter{count: 1, windowEnd: now.Add(r.window)}
		return true
	}
	if c.count >= r.maxRequests {
		return false
	}
	c.count++
	return true
}
