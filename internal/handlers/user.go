package handlers

import (
	"gate_entry/internal/helpers"
	"gate_entry/internal/middleware"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// ---------- Profile ----------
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
		if err != nil || user == nil {
			response.NotFound(c, "User not found")
			return
		}
		response.Success(c, "Profile fetched", userToResponse(user))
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

		var updates models.User
		if err := c.ShouldBindJSON(&updates); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		user.FullName = updates.FullName
		user.PhoneNumber = updates.PhoneNumber
		user.ProfilePhotoURL = updates.ProfilePhotoURL

		if err := userRepo.Update(c.Request.Context(), user); err != nil {
			response.InternalError(c, "Failed to update profile")
			return
		}
		response.Success(c, "Profile updated", userToResponse(user))
	}
}

func PatchProfileHandler(userRepo repository.UserRepository, accountRepo repository.AccountRepository) gin.HandlerFunc {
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

		var req map[string]interface{}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		// Handle password change
		if newPass, ok := req["password"].(string); ok && newPass != "" {
			account, err := accountRepo.GetByUserAndProvider(c.Request.Context(), userID, "email")
			if err != nil || account == nil {
				response.NotFound(c, "Account not found")
				return
			}
			hashed, _ := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
			hashStr := string(hashed)
			account.PasswordHash = &hashStr
			if err := accountRepo.Update(c.Request.Context(), account); err != nil {
				response.InternalError(c, "Failed to update password")
				return
			}
			delete(req, "password")
		}

		// Update other fields
		if len(req) > 0 {
			if err := userRepo.UpdateFields(c.Request.Context(), userID, req); err != nil {
				response.InternalError(c, "Failed to update profile")
				return
			}
		}

		updatedUser, _ := userRepo.GetByID(c.Request.Context(), userID)
		response.Success(c, "Profile updated", userToResponse(updatedUser))
	}
}

func GetMyDevicesHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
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

		devices, err := deviceRepo.GetByOwner(c.Request.Context(), userID, "employee")
		if err != nil {
			response.InternalError(c, "Failed to fetch devices")
			return
		}
		response.Success(c, "Devices fetched", devices)
	}
}

// ---------- Admin User Management ----------
func ListUsersHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)
		users, total, err := userRepo.ListWithCount(c.Request.Context(), pagination.Limit, (pagination.Page-1)*pagination.Limit)
		if err != nil {
			response.InternalError(c, "Failed to fetch users")
			return
		}

		responseData := make([]UserResponse, len(users))
		for i, u := range users {
			responseData[i] = userToResponse(&u)
		}

		metaMap := helpers.BuildPaginationMeta(pagination, int(total))
		paginationMeta := response.PaginationMeta{
			Page:       metaMap["page"].(int),
			Limit:      metaMap["limit"].(int),
			TotalItems: metaMap["totalItems"].(int),
			TotalPages: metaMap["totalPages"].(int),
			HasNext:    metaMap["hasNext"].(bool),
			HasPrev:    metaMap["hasPrev"].(bool),
		}

		response.PaginatedSuccess(c, "Users fetched", responseData, paginationMeta)
	}
}

func CreateUserHandler(userRepo repository.UserRepository, accountRepo repository.AccountRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			FullName    string `json:"full_name" binding:"required"`
			Email       string `json:"email" binding:"required,email"`
			Password    string `json:"password" binding:"required,min=6"`
			PhoneNumber string `json:"phone_number"`
			EmployeeID  string `json:"employee_id" binding:"required"`
			Role        string `json:"role"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		existing, _ := userRepo.GetByEmail(c.Request.Context(), req.Email)
		if existing != nil {
			response.Error(c, 409, "Email already registered", "EMAIL_EXISTS", "Email already registered", "email")
			return
		}

		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		hashedStr := string(hashedPassword)

		role := req.Role
		if role == "" {
			role = "employee"
		}

		user := &models.User{
			FullName:     req.FullName,
			PhoneNumber:  req.PhoneNumber,
			ContactEmail: req.Email,
			Role:         role,
			EmployeeID:   req.EmployeeID,
			IsActive:     true,
		}
		if err := userRepo.Create(c.Request.Context(), user); err != nil {
			response.InternalError(c, "Failed to create user")
			return
		}

		account := &models.Account{
			UserID:         user.ID,
			Provider:       "email",
			ProviderUserID: user.ID.String(),
			Email:          req.Email,
			PasswordHash:   &hashedStr,
		}
		if err := accountRepo.Create(c.Request.Context(), account); err != nil {
			response.InternalError(c, "Failed to create account")
			return
		}

		response.Created(c, "User created", userToResponse(user))
	}
}

func GetUserHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid user ID", "id")
			return
		}
		user, err := userRepo.GetByID(c.Request.Context(), id)
		if err != nil || user == nil {
			response.NotFound(c, "User not found")
			return
		}
		response.Success(c, "User fetched", userToResponse(user))
	}
}

func UpdateUserHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid user ID", "id")
			return
		}
		user, err := userRepo.GetByID(c.Request.Context(), id)
		if err != nil || user == nil {
			response.NotFound(c, "User not found")
			return
		}

		var updates models.User
		if err := c.ShouldBindJSON(&updates); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		user.FullName = updates.FullName
		user.PhoneNumber = updates.PhoneNumber
		user.Role = updates.Role
		user.IsActive = updates.IsActive

		if err := userRepo.Update(c.Request.Context(), user); err != nil {
			response.InternalError(c, "Failed to update user")
			return
		}
		response.Success(c, "User updated", userToResponse(user))
	}
}

func PatchUserHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid user ID", "id")
			return
		}
		var req map[string]interface{}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}
		if err := userRepo.UpdateFields(c.Request.Context(), id, req); err != nil {
			response.InternalError(c, "Failed to update user")
			return
		}
		updatedUser, _ := userRepo.GetByID(c.Request.Context(), id)
		response.Success(c, "User updated", userToResponse(updatedUser))
	}
}

func PromoteUserHandler(userRepo repository.UserRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		targetIDStr := c.Param("id")
		targetID, err := uuid.Parse(targetIDStr)
		if err != nil {
			response.ValidationError(c, "Invalid user ID", "id")
			return
		}
		var req struct{ Role string `json:"role" binding:"required"` }
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "role")
			return
		}

		user, err := userRepo.GetByID(c.Request.Context(), targetID)
		if err != nil || user == nil {
			response.NotFound(c, "User not found")
			return
		}

		oldRole := user.Role
		user.Role = req.Role
		if err := userRepo.Update(c.Request.Context(), user); err != nil {
			response.InternalError(c, "Failed to update role")
			return
		}

		actorIDStr, _ := middleware.GetUserID(c)
		actorID, _ := uuid.Parse(actorIDStr)
		auditRepo.Create(c.Request.Context(), &models.AuditLog{
			ActorID:    &actorID,
			Action:     "change_role",
			TargetType: "user",
			TargetID:   &targetID,
			Details:    models.JSONB{"old_role": oldRole, "new_role": req.Role},
		})

		response.Success(c, "User role updated", userToResponse(user))
	}
}

func DeactivateUserHandler(userRepo repository.UserRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		targetIDStr := c.Param("id")
		targetID, err := uuid.Parse(targetIDStr)
		if err != nil {
			response.ValidationError(c, "Invalid user ID", "id")
			return
		}
		user, err := userRepo.GetByID(c.Request.Context(), targetID)
		if err != nil || user == nil {
			response.NotFound(c, "User not found")
			return
		}
		user.IsActive = false
		if err := userRepo.Update(c.Request.Context(), user); err != nil {
			response.InternalError(c, "Failed to deactivate")
			return
		}
		actorIDStr, _ := middleware.GetUserID(c)
		actorID, _ := uuid.Parse(actorIDStr)
		auditRepo.Create(c.Request.Context(), &models.AuditLog{
			ActorID:    &actorID,
			Action:     "deactivate_user",
			TargetType: "user",
			TargetID:   &targetID,
		})
		response.Success(c, "User deactivated", nil)
	}
}

// ---------- Helpers ----------
// Uses UserResponse from auth.go (imported via package)
func userToResponse(u *models.User) UserResponse {
	return UserResponse{
		ID:         u.ID,
		FullName:   u.FullName,
		Email:      u.ContactEmail,
		Role:       u.Role,
		EmployeeID: u.EmployeeID,
	}
}