// Package middleware — HTTP middleware for the MaiMelali Business Service.
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/utils"
)

// contextKey is an unexported type for context keys to avoid collisions.
type contextKey string

const (
	ctxUserID    contextKey = "userID"
	ctxUserRoles contextKey = "userRoles"
)

// AuthMiddleware validates a Bearer JWT and injects the claims into the Gin context.
// Requests without a valid token receive 401 Unauthorized.
func AuthMiddleware(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.NewError(
				"Token autentikasi tidak ditemukan. Sertakan header Authorization: Bearer <token>.",
				models.ErrCodeUnauthorised,
			))
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwtManager.ValidateAccessToken(tokenStr)
		if err != nil {
			code := models.ErrCodeTokenInvalid
			msg := "Token tidak valid atau sudah kadaluarsa."
			if err == utils.ErrTokenExpired {
				code = models.ErrCodeTokenExpired
				msg = "Token sudah kadaluarsa. Silakan login ulang."
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.NewError(msg, code))
			return
		}

		userID, err := utils.UserIDFromClaims(claims)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.NewError(
				"Token mengandung user ID yang tidak valid.",
				models.ErrCodeTokenInvalid,
			))
			return
		}

		c.Set(string(ctxUserID), userID)
		c.Set(string(ctxUserRoles), claims.Roles)
		c.Next()
	}
}

// RequireRole returns a middleware that allows only requests whose JWT contains the specified role.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roles, _ := c.Get(string(ctxUserRoles))
		roleSlice, ok := roles.([]string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, models.NewError(
				"Kamu tidak punya izin untuk mengakses resource ini.",
				models.ErrCodeForbidden,
			))
			return
		}
		for _, r := range roleSlice {
			if r == role {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, models.NewError(
			"Kamu tidak punya izin untuk mengakses resource ini.",
			models.ErrCodeForbidden,
		))
	}
}

// GetUserIDFromContext retrieves the authenticated user's UUID from the Gin context.
// Panics if called outside of AuthMiddleware — intentional fail-fast behaviour.
func GetUserIDFromContext(c *gin.Context) uuid.UUID {
	v, exists := c.Get(string(ctxUserID))
	if !exists {
		panic("middleware: GetUserIDFromContext called without AuthMiddleware")
	}
	return v.(uuid.UUID)
}

// GetUserRolesFromContext retrieves the authenticated user's roles from the Gin context.
func GetUserRolesFromContext(c *gin.Context) []string {
	v, _ := c.Get(string(ctxUserRoles))
	roles, _ := v.([]string)
	return roles
}
