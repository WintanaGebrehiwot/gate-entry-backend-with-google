package middleware

import (
	"errors"
	"strings"

	"gate_entry/internal/config"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Context keys
const (
	ContextUserIDKey        = "user_id"
	ContextUserRoleKey      = "user_role"
	ContextUserPermissionsKey = "user_permissions"
	ContextUserKey          = "user"
	ContextRequestIDKey     = "requestID"
)

// AuthMiddleware validates JWT, fetches user, and adds request ID to context.
func AuthMiddleware(cfg *config.Config, userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Generate request ID for tracing
		requestID := uuid.New().String()
		c.Set(ContextRequestIDKey, requestID)
		c.Header("X-Request-ID", requestID)

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "Authorization header required")
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" || tokenString == authHeader {
			response.Unauthorized(c, "Invalid authorization header format")
			c.Abort()
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(cfg.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			response.Unauthorized(c, "Invalid or expired token")
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			response.Unauthorized(c, "Invalid token claims")
			c.Abort()
			return
		}

		userIDStr, ok := claims["user_id"].(string)
		if !ok {
			response.Unauthorized(c, "Invalid user ID in token")
			c.Abort()
			return
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			response.Unauthorized(c, "Malformed user ID")
			c.Abort()
			return
		}

		user, err := userRepo.GetByID(c.Request.Context(), userID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				response.Unauthorized(c, "User not found or inactive")
				c.Abort()
				return
			}
			response.InternalError(c, "Database error")
			c.Abort()
			return
		}
		if user == nil || !user.IsActive {
			response.Unauthorized(c, "User not found or inactive")
			c.Abort()
			return
		}

		c.Set(ContextUserIDKey, user.ID.String())
		c.Set(ContextUserRoleKey, user.Role)
		c.Set(ContextUserPermissionsKey, user.Permissions)
		c.Set(ContextUserKey, user)

		c.Next()
	}
}

// GetRequestID retrieves the request ID from context
func GetRequestID(c *gin.Context) (string, bool) {
	id, exists := c.Get(ContextRequestIDKey)
	if !exists {
		return "", false
	}
	return id.(string), true
}

// Existing helper functions remain unchanged
func GetUserID(c *gin.Context) (string, bool) {
	id, exists := c.Get(ContextUserIDKey)
	if !exists {
		return "", false
	}
	return id.(string), true
}

func GetUserRole(c *gin.Context) (string, bool) {
	role, exists := c.Get(ContextUserRoleKey)
	if !exists {
		return "", false
	}
	return role.(string), true
}

func GetUserPermissions(c *gin.Context) (models.JSONB, bool) {
	perms, exists := c.Get(ContextUserPermissionsKey)
	if !exists {
		return nil, false
	}
	return perms.(models.JSONB), true
}

func GetUser(c *gin.Context) (*models.User, bool) {
	u, exists := c.Get(ContextUserKey)
	if !exists {
		return nil, false
	}
	return u.(*models.User), true
}