// Package middleware — JWT auth, role enforcement, CORS, and request logging.
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maimelali/point-service/internal/models"
	"github.com/maimelali/point-service/internal/utils"
)

// Context keys used to store validated claims downstream.
const (
	ContextKeyUserID    = "user_id"
	ContextKeyUserEmail = "user_email"
	ContextKeyUserRoles = "user_roles"
)

// AuthMiddleware validates the Authorization: Bearer <jwt> header.
// On success it stores user_id, user_email, and user_roles in gin.Context.
// On failure it aborts with 401 and a standard error envelope.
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

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.NewError(
				"Format token tidak valid. Gunakan: Authorization: Bearer <token>.",
				models.ErrCodeTokenInvalid,
			))
			return
		}

		claims, err := jwtManager.ValidateAccessToken(parts[1])
		if err != nil {
			code, msg := models.ErrCodeTokenInvalid, "Token tidak valid."
			if err == utils.ErrTokenExpired {
				code = models.ErrCodeTokenExpired
				msg = "Token sudah kedaluwarsa. Silakan refresh token kamu."
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.NewError(msg, code))
			return
		}

		userID, err := utils.UserIDFromClaims(claims)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				models.NewError("Token tidak valid.", models.ErrCodeTokenInvalid))
			return
		}

		c.Set(ContextKeyUserID, userID)
		c.Set(ContextKeyUserEmail, claims.Email)
		c.Set(ContextKeyUserRoles, claims.Roles)
		c.Next()
	}
}

// RequireRole aborts with 403 if the authenticated user does not have the specified role.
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

// GetUserIDFromContext extracts the authenticated user's UUID from gin context.
// Panics if called on a route not protected by AuthMiddleware — intentional fail-fast.
func GetUserIDFromContext(c *gin.Context) uuid.UUID {
	v, exists := c.Get(ContextKeyUserID)
	if !exists {
		panic("middleware: GetUserIDFromContext called without AuthMiddleware")
	}
	return v.(uuid.UUID)
}

// GetUserRolesFromContext extracts the authenticated user's roles slice from gin context.
func GetUserRolesFromContext(c *gin.Context) []string {
	v, _ := c.Get(ContextKeyUserRoles)
	roles, _ := v.([]string)
	return roles
}
