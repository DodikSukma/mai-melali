// Package middleware — HTTP middleware for the MaiMelali Business Service.
package middleware

import (
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RequestLoggerMiddleware logs method, path, status, latency and request-ID for every request.
func RequestLoggerMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		requestID := uuid.New().String()
		c.Header("X-Request-ID", requestID)

		c.Next()

		logger.InfoContext(c.Request.Context(), "http request",
			slog.String("request_id", requestID),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", c.Writer.Status()),
			slog.Duration("latency", time.Since(start)),
			slog.String("ip", c.ClientIP()),
		)
	}
}

// ipBucket tracks the request count for a single IP within a sliding window.
type ipBucket struct {
	mu       sync.Mutex
	requests []time.Time
}

var (
	rateMu  sync.Mutex
	buckets = map[string]*ipBucket{}
)

// RateLimitMiddleware enforces a per-IP sliding-window rate limit.
// requests is the max number of requests allowed in the given window duration.
func RateLimitMiddleware(requests int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		rateMu.Lock()
		b, ok := buckets[ip]
		if !ok {
			b = &ipBucket{}
			buckets[ip] = b
		}
		rateMu.Unlock()

		b.mu.Lock()
		now := time.Now()
		cutoff := now.Add(-window)
		var recent []time.Time
		for _, t := range b.requests {
			if t.After(cutoff) {
				recent = append(recent, t)
			}
		}
		recent = append(recent, now)
		b.requests = recent
		count := len(recent)
		b.mu.Unlock()

		if count > requests {
			c.Header("Retry-After", window.String())
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Terlalu banyak permintaan. Coba lagi nanti.",
				"error":   gin.H{"code": "RATE_LIMIT_EXCEEDED", "details": []struct{}{}},
			})
			return
		}
		c.Next()
	}
}
