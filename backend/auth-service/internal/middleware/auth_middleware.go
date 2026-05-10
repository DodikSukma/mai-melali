// Package middleware provides Gin middleware for the auth service:
// JWT validation, CORS, and structured request logging.
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maimelali/auth-service/internal/models"
	"github.com/maimelali/auth-service/internal/utils"
)

// ContextKeyUserID is the gin.Context key under which the authenticated
// user's UUID is stored after JWT validation.
const ContextKeyUserID = "user_id"

// ContextKeyUserEmail is the gin.Context key for the authenticated user's email.
const ContextKeyUserEmail = "user_email"

// ContextKeyUserRoles is the gin.Context key for the authenticated user's roles slice.
const ContextKeyUserRoles = "user_roles"

// AuthMiddleware returns a Gin handler that validates the Authorization header.
// On success it stores user_id, user_email, and user_roles in the context.
// On failure it aborts the request with 401 and a standard error envelope.
func AuthMiddleware(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.NewError(
				"Token autentikasi tidak ditemukan. Sertakan header Authorization: Bearer <token>.",
				models.ErrCodeUnauthorised,
			))
			return
		}

		// Expect "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.NewError(
				"Format token tidak valid. Gunakan: Authorization: Bearer <token>.",
				models.ErrCodeTokenInvalid,
			))
			return
		}

		tokenString := parts[1]
		claims, err := jwtManager.ValidateAccessToken(tokenString)
		if err != nil {
			code := models.ErrCodeTokenInvalid
			msg := "Token tidak valid."
			if err == utils.ErrTokenExpired {
				code = models.ErrCodeTokenExpired
				msg = "Token sudah kedaluwarsa. Silakan refresh token kamu."
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.NewError(msg, code))
			return
		}

		// Parse the user UUID from the claims subject
		userID, err := uuid.Parse(claims.UserID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.NewError(
				"Token tidak valid.",
				models.ErrCodeTokenInvalid,
			))
			return
		}

		// Store validated claims in context for downstream handlers
		c.Set(ContextKeyUserID, userID)
		c.Set(ContextKeyUserEmail, claims.Email)
		c.Set(ContextKeyUserRoles, claims.Roles)
		c.Next()
	}
}

// GetUserIDFromContext extracts the authenticated user's UUID from the Gin context.
// Panics if called outside of a route protected by AuthMiddleware.
func GetUserIDFromContext(c *gin.Context) uuid.UUID {
	v, exists := c.Get(ContextKeyUserID)
	if !exists {
		panic("middleware: GetUserIDFromContext called without AuthMiddleware")
	}
	return v.(uuid.UUID)
}

// RequireRole returns middleware that allows only users with the specified role.
// Must be chained after AuthMiddleware.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		rolesVal, _ := c.Get(ContextKeyUserRoles)
		roles, _ := rolesVal.([]string)
		for _, r := range roles {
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
