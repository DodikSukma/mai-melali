// Package middleware — structured request/response logging and rate limiting.
package middleware

import (
	"log/slog"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maimelali/auth-service/internal/models"
)

// RequestLoggerMiddleware logs every HTTP request with its method, path,
// status code, latency, and client IP using the structured slog logger.
// A unique request ID (X-Request-ID) is added to every response for tracing.
func RequestLoggerMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Assign or forward request ID for distributed tracing
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()

		logFn := logger.InfoContext
		if statusCode >= 500 {
			logFn = logger.ErrorContext
		} else if statusCode >= 400 {
			logFn = logger.WarnContext
		}

		logFn(c.Request.Context(),
			"http request",
			slog.String("request_id", requestID),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", statusCode),
			slog.Duration("latency", latency),
			slog.String("ip", c.ClientIP()),
			slog.String("user_agent", c.Request.UserAgent()),
		)
	}
}

// RateLimitMiddleware implements a simple in-memory sliding-window rate limiter
// keyed by client IP address. maxRequests requests are allowed per window duration.
// Exceeding the limit returns HTTP 429 with a standard error envelope.
func RateLimitMiddleware(maxRequests int, window time.Duration) gin.HandlerFunc {
	limiter := newIPRateLimiter(maxRequests, window)

	return func(c *gin.Context) {
		if !limiter.Allow(c.ClientIP()) {
			c.AbortWithStatusJSON(429, models.NewError(
				"Terlalu banyak percobaan. Coba lagi dalam beberapa saat.",
				models.ErrCodeRateLimit,
			))
			return
		}
		c.Next()
	}
}

// ── Simple in-memory IP rate limiter ──────────────────────────────────────

// ipRateLimiter tracks request counts per IP using a sliding window.
type ipRateLimiter struct {
	mu          sync.Mutex
	maxRequests int
	window      time.Duration
	counters    map[string]*ipCounter
}

// ipCounter holds the count and window boundary for a single IP.
type ipCounter struct {
	count     int
	windowEnd time.Time
}

// newIPRateLimiter constructs an ipRateLimiter with the given limits.
func newIPRateLimiter(maxRequests int, window time.Duration) *ipRateLimiter {
	return &ipRateLimiter{
		maxRequests: maxRequests,
		window:      window,
		counters:    make(map[string]*ipCounter),
	}
}

// Allow returns true if the IP address is within its quota, false if rate-limited.
func (r *ipRateLimiter) Allow(ip string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	c, exists := r.counters[ip]
	if !exists || now.After(c.windowEnd) {
		r.counters[ip] = &ipCounter{count: 1, windowEnd: now.Add(r.window)}
		return true
	}
	if c.count >= r.maxRequests {
		return false
	}
	c.count++
	return true
}
