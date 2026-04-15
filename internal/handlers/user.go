package handlers

import (
	"net/http"

	"gate_entry/internal/middleware"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// GetProfileHandler returns the authenticated user's profile.
func GetProfileHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		user, err := userRepo.GetByID(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		if user == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		c.JSON(http.StatusOK, userToResponse(user))
	}
}

// UpdateProfileHandler updates the authenticated user's profile.
func UpdateProfileHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		user, err := userRepo.GetByID(c.Request.Context(), userID)
		if err != nil || user == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		var updates map[string]interface{}
		if err := c.ShouldBindJSON(&updates); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Apply allowed updates (e.g., FullName, PhoneNumber, ProfilePhotoURL)
		if val, ok := updates["full_name"]; ok {
			if s, ok := val.(string); ok {
				user.FullName = s
			}
		}
		if val, ok := updates["phone_number"]; ok {
			if s, ok := val.(string); ok {
				user.PhoneNumber = s
			}
		}
		if val, ok := updates["profile_photo_url"]; ok {
			if s, ok := val.(string); ok {
				user.ProfilePhotoURL = s
			}
		}
		// Prevent changing role, employee_id, or email here

		if err := userRepo.Update(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
			return
		}

		c.JSON(http.StatusOK, userToResponse(user))
	}
}

// ListUsersHandler returns a list of users (admin only).
func ListUsersHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}

		limit := 50
		offset := 0
		users, err := userRepo.List(c.Request.Context(), limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		response := make([]UserResponse, len(users))
		for i, u := range users {
			response[i] = userToResponse(&u)
		}
		c.JSON(http.StatusOK, response)
	}
}

// CreateUserHandler creates a new user (admin only).
func CreateUserHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}

		var user models.User
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if user.Role == "" {
			user.Role = "employee"
		}
		if err := userRepo.Create(c.Request.Context(), &user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}
		c.JSON(http.StatusCreated, userToResponse(&user))
	}
}

// Helper
func userToResponse(u *models.User) UserResponse {
	return UserResponse{
		ID:         u.ID,
		FullName:   u.FullName,
		Email:      u.ContactEmail,
		Role:       u.Role,
		EmployeeID: u.EmployeeID,
	}
}