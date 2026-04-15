package middleware

import (
	"errors"
	"net/http"
	"strings"

	"gate_entry/internal/config"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Context keys for storing user information
const (
	ContextUserIDKey        = "user_id"
	ContextUserRoleKey      = "user_role"
	ContextUserPermissionsKey = "user_permissions"
	ContextUserKey          = "user"
)

// AuthMiddleware validates the JWT, fetches the user from DB, and stores
// essential user data in the Gin context.
func AuthMiddleware(cfg *config.Config, userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" || tokenString == authHeader {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			return
		}

		// 2. Parse and validate the JWT
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(cfg.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			return
		}

		// 3. Extract user ID from claims
		userIDStr, ok := claims["user_id"].(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID in token"})
			return
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Malformed user ID"})
			return
		}

		// 4. Fetch the user from the database (ensure they exist and are active)
		user, err := userRepo.GetByID(c.Request.Context(), userID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "User not found or inactive"})
				return
			}
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		if user == nil || !user.IsActive {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "User not found or inactive"})
			return
		}

		// 5. Store user information in the Gin context
		c.Set(ContextUserIDKey, user.ID.String())
		c.Set(ContextUserRoleKey, user.Role)
		c.Set(ContextUserPermissionsKey, user.Permissions)
		c.Set(ContextUserKey, user)

		c.Next()
	}
}

// GetUserID retrieves the authenticated user's ID from the context.
func GetUserID(c *gin.Context) (string, bool) {
	id, exists := c.Get(ContextUserIDKey)
	if !exists {
		return "", false
	}
	return id.(string), true
}

// GetUserRole retrieves the authenticated user's role from the context.
func GetUserRole(c *gin.Context) (string, bool) {
	role, exists := c.Get(ContextUserRoleKey)
	if !exists {
		return "", false
	}
	return role.(string), true
}

// GetUserPermissions retrieves the authenticated user's permissions from the context.
func GetUserPermissions(c *gin.Context) (models.JSONB, bool) {
	perms, exists := c.Get(ContextUserPermissionsKey)
	if !exists {
		return nil, false
	}
	return perms.(models.JSONB), true
}

// GetUser retrieves the full authenticated user object from the context.
func GetUser(c *gin.Context) (*models.User, bool) {
	u, exists := c.Get(ContextUserKey)
	if !exists {
		return nil, false
	}
	return u.(*models.User), true
}