package middleware

import (
	"gate_entry/internal/response"
	"github.com/gin-gonic/gin"
)

// HasPermission checks if the current user has a specific permission or is super admin.
func HasPermission(c *gin.Context, perm string) bool {
	user, exists := GetUser(c)
	if !exists {
		return false
	}
	// Super admin bypasses all permissions
	if user.IsSuperAdmin {
		return true
	}
	// Check if user has the specific permission
	if user.Permissions != nil {
		if val, ok := user.Permissions[perm]; ok {
			if b, isBool := val.(bool); isBool && b {
				return true
			}
		}
	}
	return false
}

// RequirePermission is a middleware that aborts the request if the user lacks the permission.
func RequirePermission(perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !HasPermission(c, perm) {
			response.Forbidden(c, "Insufficient permissions")
			c.Abort()
			return
		}
		c.Next()
	}
}