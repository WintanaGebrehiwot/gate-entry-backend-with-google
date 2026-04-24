package handlers

import (
	"net/http"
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

// GetProfileHandler godoc
// @Summary      Get own profile
// @Description  Returns the profile of the currently authenticated user
// @Tags         users
// @Produce      json
// @Success      200  {object}  response.ApiResponse{data=UserResponse}
// @Failure      401  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/me [get]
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

// UpdateProfileHandler godoc
// @Summary      Full update of own profile
// @Description  Replaces all updatable profile fields for the authenticated user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request  body      models.User  true  "User profile fields"
// @Success      200      {object}  response.ApiResponse{data=UserResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      401      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/me [put]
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

// PatchProfileHandler godoc
// @Summary      Partial update of own profile
// @Description  Updates only the provided fields (including password change) for the authenticated user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request  body      object{password=string,full_name=string,phone_number=string,profile_photo_url=string}  false  "Fields to update"
// @Success      200      {object}  response.ApiResponse{data=UserResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      401      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/me [patch]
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

// GetMyDevicesHandler godoc
// @Summary      Get own registered devices
// @Tags         users
// @Produce      json
// @Success      200  {object}  response.ApiResponse{data=[]models.Device}
// @Failure      401  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/me/devices [get]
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

// ListUsersHandler godoc
// @Summary      List all users (admin only)
// @Tags         users
// @Produce      json
// @Param        page   query     int  false  "Page number"     default(1)
// @Param        limit  query     int  false  "Items per page"  default(20)
// @Success      200    {object}  response.ApiResponse{data=[]UserResponse}
// @Failure      500    {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users [get]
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

// CreateUserHandler godoc
// @Summary      Create a new user (admin only)
// @Description  Creates a user with a specified role and an associated email/password account.
//               If no password is supplied, a default password "Hello@123456" is assigned.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request  body      object{full_name=string,email=string,password=string,phone_number=string,employee_id=string,role=string}  true  "User details"
// @Success      201      {object}  response.ApiResponse{data=UserResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      409      {object}  response.ApiResponse
// @Failure      500      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users [post]
func CreateUserHandler(userRepo repository.UserRepository, accountRepo repository.AccountRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			FullName    string `json:"full_name" binding:"required"`
			Email       string `json:"email" binding:"required,email"`
			Password    string `json:"password" binding:"omitempty,min=6"` // optional
			PhoneNumber string `json:"phone_number"`
			EmployeeID  string `json:"employee_id" binding:"required"`
			Role        string `json:"role"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		// Default password if none provided
		if req.Password == "" {
			req.Password = "Hello@123456"
		}

		// Check email uniqueness
		existing, _ := userRepo.GetByEmail(c.Request.Context(), req.Email)
		if existing != nil {
			response.Error(c, http.StatusConflict, "Email already registered", "EMAIL_EXISTS", "Email already registered", "email")
			return
		}

		// Check phone number uniqueness (if provided)
		if req.PhoneNumber != "" {
			existingPhone, _ := userRepo.GetByPhoneNumber(c.Request.Context(), req.PhoneNumber)
			if existingPhone != nil {
				response.Error(c, http.StatusConflict, "Phone number already registered", "PHONE_EXISTS", "Phone number already registered", "phone_number")
				return
			}
		}

		// Check employee ID uniqueness
		existingEmp, _ := userRepo.GetByEmployeeID(c.Request.Context(), req.EmployeeID)
		if existingEmp != nil {
			response.Error(c, http.StatusConflict, "Employee ID already exists", "EMPLOYEE_ID_EXISTS", "Employee ID already registered", "employee_id")
			return
		}

		// Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			response.InternalError(c, "Failed to process password")
			return
		}
		hashedStr := string(hashedPassword)

		// Default role
		role := req.Role
		if role == "" {
			role = "employee"
		}

		// Create user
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

		// Create email account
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

// GetUserHandler godoc
// @Summary      Get user by ID (admin only)
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "User ID"
// @Success      200  {object}  response.ApiResponse{data=UserResponse}
// @Failure      400  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/{id} [get]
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

// UpdateUserHandler godoc
// @Summary      Full update of a user (admin only)
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id       path      string       true  "User ID"
// @Param        request  body      models.User  true  "User fields"
// @Success      200      {object}  response.ApiResponse{data=UserResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/{id} [put]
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

// PatchUserHandler godoc
// @Summary      Partial update of a user (admin only)
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id       path      string  true  "User ID"
// @Param        request  body      object  true  "Fields to update"
// @Success      200      {object}  response.ApiResponse{data=UserResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/{id} [patch]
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

// PromoteUserHandler godoc
// @Summary      Change user role (admin only)
// @Description  Promotes or changes the role of a user (e.g., employee to admin)
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id       path      string  true  "User ID"
// @Param        request  body      object{role=string}  true  "New role"
// @Success      200      {object}  response.ApiResponse{data=UserResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/{id}/promote [post]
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

// DeactivateUserHandler godoc
// @Summary      Deactivate a user (admin only)
// @Description  Sets the user's active status to false
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "User ID"
// @Success      200  {object}  response.ApiResponse
// @Failure      400  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/{id}/deactivate [post]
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
func userToResponse(u *models.User) UserResponse {
	return UserResponse{
		ID:         u.ID,
		FullName:   u.FullName,
		Email:      u.ContactEmail,
		Role:       u.Role,
		EmployeeID: u.EmployeeID,
	}
}