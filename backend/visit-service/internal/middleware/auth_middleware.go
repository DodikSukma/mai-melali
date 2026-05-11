// Package middleware provides Gin middleware for the Visit Service.
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/maimelali/visit-service/internal/models"
	"github.com/maimelali/visit-service/internal/utils"
)

// claimsKey is the context key used to store validated JWT claims.
const claimsKey = "claims"

// AuthMiddleware validates the Bearer JWT on every request.
// Aborts with 401 if the token is missing, invalid, or expired.
func AuthMiddleware(jm *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.APIError{
				Error: models.ErrorBody{Code: models.ErrCodeUnauthorized, Message: "Token tidak ditemukan"},
			})
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := jm.ValidateToken(tokenStr)
		if err != nil {
			msg := "Token tidak valid"
			if err == utils.ErrTokenExpired {
				msg = "Token sudah kadaluarsa"
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.APIError{
				Error: models.ErrorBody{Code: models.ErrCodeUnauthorized, Message: msg},
			})
			return
		}

		c.Set(claimsKey, claims)
		c.Next()
	}
}

// RequireRole aborts with 403 if the authenticated user does not hold the given role.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := c.MustGet(claimsKey).(*utils.JWTClaims)
		if !ok || !claims.HasRole(role) {
			c.AbortWithStatusJSON(http.StatusForbidden, models.APIError{
				Error: models.ErrorBody{Code: models.ErrCodeForbidden, Message: "Akses ditolak: role tidak sesuai"},
			})
			return
		}
		c.Next()
	}
}

// MustClaims extracts the JWTClaims from the Gin context.
// It panics if called outside of AuthMiddleware — callers must ensure middleware is applied.
func MustClaims(c *gin.Context) *utils.JWTClaims {
	return c.MustGet(claimsKey).(*utils.JWTClaims)
}
