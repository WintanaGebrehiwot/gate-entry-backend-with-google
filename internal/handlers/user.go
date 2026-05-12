package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"gate_entry/internal/config"
	"gate_entry/internal/helpers"
	"gate_entry/internal/middleware"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"
	"gate_entry/types"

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
// @Success      200  {object}  response.ApiResponse{data=types.UserResponse}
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
// @Success      200      {object}  response.ApiResponse{data=types.UserResponse}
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
// @Success      200      {object}  response.ApiResponse{data=types.UserResponse}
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
// @Success      200  {object}  response.ApiResponse{data=[]types.DeviceResponse}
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

		// Convert to response type
		out := make([]types.DeviceResponse, len(devices))
		for i, d := range devices {
			out[i] = deviceToResponse(&d)
		}
		response.Success(c, "Devices fetched", out)
	}
}

// UploadProfilePhotoHandler godoc
// @Summary      Upload profile photo
// @Description  Uploads a profile photo for the authenticated user (multipart/form-data only)
// @Tags         users
// @Accept       multipart/form-data
// @Produce      json
// @Param        profile_photo  formData  file  true  "Profile photo image file"
// @Success      200  {object}  response.ApiResponse{data=types.UserResponse}
// @Failure      400  {object}  response.ApiResponse
// @Failure      401  {object}  response.ApiResponse
// @Failure      500  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/me/profile-photo [post]
func UploadProfilePhotoHandler(
	userRepo repository.UserRepository,
	cfg *config.Config,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get authenticated user ID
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

		// Get user from DB
		user, err := userRepo.GetByID(c.Request.Context(), userID)
		if err != nil || user == nil {
			response.NotFound(c, "User not found")
			return
		}

		// Parse multipart form (max 5 MB)
		if err := c.Request.ParseMultipartForm(5 << 20); err != nil {
			response.ValidationError(c, "Failed to parse form data: "+err.Error(), "")
			return
		}

		// Get the uploaded file
		file, err := c.FormFile("profile_photo")
		if err != nil {
			response.ValidationError(c, "Profile photo is required", "profile_photo")
			return
		}

		// Validate file type (optional but recommended)
		contentType := file.Header.Get("Content-Type")
		if contentType != "image/jpeg" && contentType != "image/jpg" && contentType != "image/png" && contentType != "image/webp" {
			response.ValidationError(c, "Only JPEG, PNG, or WEBP images are allowed", "profile_photo")
			return
		}

		// Create upload directory if not exists
		uploadPath := cfg.UploadPath + "/profiles"
		if err := os.MkdirAll(uploadPath, 0755); err != nil {
			response.InternalError(c, "Failed to create upload directory")
			return
		}

		// Generate unique filename
		ext := filepath.Ext(file.Filename)
		if ext == "" {
			ext = ".jpg"
		}
		filename := uuid.New().String() + ext
		dst := filepath.Join(uploadPath, filename)

		// Save file
		if err := c.SaveUploadedFile(file, dst); err != nil {
			response.InternalError(c, "Failed to save profile photo")
			return
		}

		// Build public URL
		photoURL := fmt.Sprintf("%s/uploads/profiles/%s", cfg.BaseURL, filename)

		// Update user's profile photo URL
		user.ProfilePhotoURL = photoURL
		if err := userRepo.Update(c.Request.Context(), user); err != nil {
			response.InternalError(c, "Failed to update profile photo")
			return
		}

		response.Success(c, "Profile photo updated", userToResponse(user))
	}
}

// ---------- Admin User Management ----------

// ListUsersHandler godoc
// @Summary      List all users (admin only)
// @Tags         users
// @Produce      json
// @Param        page   query     int  false  "Page number"     default(1)
// @Param        limit  query     int  false  "Items per page"  default(20)
// @Success      200    {object}  response.ApiResponse{data=[]types.UserResponse}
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

		responseData := make([]types.UserResponse, len(users))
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
// @Description  Creates a user with a specified role and an email/password account.
//
//	Validates strict roles (employee, admin, guard) and cross-table uniqueness.
//	Employee ID is optional – leave it empty to store as NULL.
//
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request  body      types.CreateUserRequest  true  "User details"
// @Success      201      {object}  response.ApiResponse{data=types.UserResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      409      {object}  response.ApiResponse
// @Failure      500      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users [post]
func CreateUserHandler(
	userRepo repository.UserRepository,
	accountRepo repository.AccountRepository,
	visitorRepo repository.VisitorRepository,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.CreateUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		// Strict role validation
		if req.Role != "" && !types.IsValidRole(req.Role) {
			response.ValidationError(c, "Invalid role; allowed: employee, admin, guard", "role")
			return
		}

		// Default password if none provided
		if req.Password == "" {
			req.Password = "Hello@123456"
		}

		// Cross-table uniqueness validation
		if err := validateUniqueFields(c.Request.Context(), userRepo, visitorRepo,
			req.Email, req.PhoneNumber, req.NationalID); err != nil {
			response.Error(c, http.StatusConflict, err.Error(), "DUPLICATE_FIELD", err.Error(), "")
			return
		}

		// Check email uniqueness (redundant but safe)
		existing, _ := userRepo.GetByEmail(c.Request.Context(), req.Email)
		if existing != nil {
			response.Error(c, http.StatusConflict, "Email already registered", "EMAIL_EXISTS", "Email already registered", "email")
			return
		}

		// Check employee ID uniqueness only if provided
		if req.EmployeeID != "" {
			existingEmp, _ := userRepo.GetByEmployeeID(c.Request.Context(), req.EmployeeID)
			if existingEmp != nil {
				response.Error(c, http.StatusConflict, "Employee ID already exists", "EMPLOYEE_ID_EXISTS", "Employee ID already registered", "employee_id")
				return
			}
		}

		// Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			response.InternalError(c, "Failed to process password")
			return
		}
		hashedStr := string(hashedPassword)

		role := req.Role
		if role == "" {
			role = types.RoleEmployee
		}

		user := &models.User{
			FullName:     req.FullName,
			PhoneNumber:  &req.PhoneNumber,
			ContactEmail: req.Email,
			Role:         role,
			IsActive:     true,
		}
		// Optional employee ID – set pointer or leave nil
		if req.EmployeeID != "" {
			user.EmployeeID = &req.EmployeeID
		}
		if req.NationalID != "" {
			user.NationalID = &req.NationalID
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

// GetUserHandler godoc
// @Summary      Get user by ID (admin only)
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "User ID"
// @Success      200  {object}  response.ApiResponse{data=types.UserResponse}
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
// @Success      200      {object}  response.ApiResponse{data=types.UserResponse}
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

		// Validate role if changed
		if updates.Role != "" && !types.IsValidRole(updates.Role) {
			response.ValidationError(c, "Invalid role; allowed: employee, admin, guard", "role")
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
// @Success      200      {object}  response.ApiResponse{data=types.UserResponse}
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

		// If role is provided, validate it
		if roleVal, ok := req["role"].(string); ok && roleVal != "" {
			if !types.IsValidRole(roleVal) {
				response.ValidationError(c, "Invalid role; allowed: employee, admin, guard", "role")
				return
			}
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
// @Description  Promotes or changes the role of a user; validates the new role is allowed.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id       path      string  true  "User ID"
// @Param        request  body      object{role=string}  true  "New role"
// @Success      200      {object}  response.ApiResponse{data=types.UserResponse}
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
		var req struct {
			Role string `json:"role" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "role")
			return
		}

		if !types.IsValidRole(req.Role) {
			response.ValidationError(c, "Invalid role; allowed: employee, admin, guard", "role")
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

// GetUserPermissionsHandler godoc
// @Summary      Get user permissions
// @Description  Returns the permission set of a specific user. Requires `manage_users` permission.
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "User ID"
// @Success      200  {object}  response.ApiResponse{data=models.JSONB}
// @Failure      400  {object}  response.ApiResponse
// @Failure      403  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Failure      500  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/{id}/permissions [get]
func GetUserPermissionsHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !middleware.HasPermission(c, types.PermManageUsers) {
			response.Forbidden(c, "Insufficient permissions")
			return
		}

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

		response.Success(c, "Permissions fetched", user.Permissions)
	}
}

// UpdateUserPermissionsHandler godoc
// @Summary      Update user permissions
// @Description  Replaces the permission set for a user. **Super admins** can grant any permission, including `super_admin`. Users with `manage_users` can set only normal permissions (they cannot grant `super_admin`). Permissions are defined as key/value pairs where the value is `true` or `false`.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id       path      string                         true  "User ID"
// @Param        request  body      types.UpdatePermissionsRequest true  "Permissions to set"
// @Success      200      {object}  response.ApiResponse{data=models.JSONB}
// @Failure      400      {object}  response.ApiResponse
// @Failure      401      {object}  response.ApiResponse
// @Failure      403      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Failure      500      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/users/{id}/permissions [put]
func UpdateUserPermissionsHandler(userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		currentUser, _ := middleware.GetUser(c)
		if currentUser == nil {
			response.Unauthorized(c, "Authentication required")
			return
		}

		// Only super admin or user with manage_users can change permissions
		if !currentUser.IsSuperAdmin && !middleware.HasPermission(c, types.PermManageUsers) {
			response.Forbidden(c, "Insufficient permissions")
			return
		}

		targetIDStr := c.Param("id")
		targetID, err := uuid.Parse(targetIDStr)
		if err != nil {
			response.ValidationError(c, "Invalid user ID", "id")
			return
		}

		var req types.UpdatePermissionsRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "permissions")
			return
		}

		// Validate permission keys are valid
		for k := range req.Permissions {
			valid := false
			for _, p := range types.AllPermissions {
				if k == p {
					valid = true
					break
				}
			}
			if !valid && k != types.PermSuperAdmin {
				response.ValidationError(c, "Invalid permission: "+k, "permissions")
				return
			}
		}

		// Non-super admin cannot grant super_admin permission
		if !currentUser.IsSuperAdmin {
			if _, ok := req.Permissions[types.PermSuperAdmin]; ok {
				response.Forbidden(c, "Only super admin can grant super_admin permission")
				return
			}
		}

		user, err := userRepo.GetByID(c.Request.Context(), targetID)
		if err != nil || user == nil {
			response.NotFound(c, "User not found")
			return
		}

		// Build JSONB with only bool values
		newPerms := make(models.JSONB)
		for k, v := range req.Permissions {
			newPerms[k] = v
		}
		user.Permissions = newPerms

		if err := userRepo.Update(c.Request.Context(), user); err != nil {
			response.InternalError(c, "Failed to update permissions")
			return
		}

		response.Success(c, "Permissions updated", user.Permissions)
	}
}

// ---------- Helpers ----------
func userToResponse(u *models.User) types.UserResponse {
    // Safely handle nil PhoneNumber
    phoneNumber := ""
    if u.PhoneNumber != nil {
        phoneNumber = *u.PhoneNumber
    }

    return types.UserResponse{
        ID:              u.ID,
        FullName:        u.FullName,
        Email:           u.ContactEmail,
        PhoneNumber:     phoneNumber,
        Role:            u.Role,
        EmployeeID:      u.EmployeeID,
        NationalID:      u.NationalID,
        ProfilePhotoURL: u.ProfilePhotoURL,
        IsSuperAdmin:    u.IsSuperAdmin,
        Permissions:     u.Permissions,
    }
}