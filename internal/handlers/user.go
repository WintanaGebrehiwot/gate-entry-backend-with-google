package handlers

import (
	"gate_entry/internal/helpers"
	"gate_entry/internal/middleware"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetProfileHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, ok := middleware.GetUserID(c)
		if !ok {
			response.Unauthorized(c, "Authentication required")
			return
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			response.ValidationError(c, "Invalid user ID", "")
			return
		}

		user, err := userRepo.GetByID(c.Request.Context(), userID)
		if err != nil {
			response.InternalError(c, "Database error")
			return
		}
		if user == nil {
			response.NotFound(c, "User not found")
			return
		}

		response.Success(c, "Profile fetched successfully", userToResponse(user))
	}
}

func UpdateProfileHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, ok := middleware.GetUserID(c)
		if !ok {
			response.Unauthorized(c, "Authentication required")
			return
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			response.ValidationError(c, "Invalid user ID", "")
			return
		}

		user, err := userRepo.GetByID(c.Request.Context(), userID)
		if err != nil || user == nil {
			response.NotFound(c, "User not found")
			return
		}

		var updates map[string]interface{}
		if err := c.ShouldBindJSON(&updates); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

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

		if err := userRepo.Update(c.Request.Context(), user); err != nil {
			response.InternalError(c, "Failed to update profile")
			return
		}

		response.Success(c, "Profile updated successfully", userToResponse(user))
	}
}

func ListUsersHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" {
			response.Forbidden(c, "Admin access required")
			return
		}

		pagination := helpers.GetPagination(c)
		users, err := userRepo.List(c.Request.Context(), pagination.Limit, (pagination.Page-1)*pagination.Limit)
		if err != nil {
			response.InternalError(c, "Failed to fetch users")
			return
		}

		responseData := make([]UserResponse, len(users))
		for i, u := range users {
			responseData[i] = userToResponse(&u)
		}

		total := len(users) // placeholder
		metaMap := helpers.BuildPaginationMeta(pagination, total)
		paginationMeta := response.PaginationMeta{
			Page:       metaMap["page"].(int),
			Limit:      metaMap["limit"].(int),
			TotalItems: metaMap["totalItems"].(int),
			TotalPages: metaMap["totalPages"].(int),
			HasNext:    metaMap["hasNext"].(bool),
			HasPrev:    metaMap["hasPrev"].(bool),
		}

		response.PaginatedSuccess(c, "Users fetched successfully", responseData, paginationMeta)
	}
}

func CreateUserHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" {
			response.Forbidden(c, "Admin access required")
			return
		}

		var user models.User
		if err := c.ShouldBindJSON(&user); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		if user.Role == "" {
			user.Role = "employee"
		}
		if err := userRepo.Create(c.Request.Context(), &user); err != nil {
			response.InternalError(c, "Failed to create user")
			return
		}
		response.Created(c, "User created successfully", userToResponse(&user))
	}
}

func userToResponse(u *models.User) UserResponse {
	return UserResponse{
		ID:         u.ID,
		FullName:   u.FullName,
		Email:      u.ContactEmail,
		Role:       u.Role,
		EmployeeID: u.EmployeeID,
	}
}