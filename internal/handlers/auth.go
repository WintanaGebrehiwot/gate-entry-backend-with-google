package handlers

import (
	"net/http"
	"time"

	"gate_entry/internal/config"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	FullName    string `json:"full_name" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=6"`
	PhoneNumber string `json:"phone_number"`
	EmployeeID  string `json:"employee_id" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token     string       `json:"token"`
	User      UserResponse `json:"user"`
	ExpiresAt int64        `json:"expires_at"`
}

type UserResponse struct {
	ID         uuid.UUID `json:"id"`
	FullName   string    `json:"full_name"`
	Email      string    `json:"email"`
	Role       string    `json:"role"`
	EmployeeID string    `json:"employee_id"`
}

// RegisterHandler godoc
// @Summary      Register a new employee
// @Description  Creates a user account with role "employee" and an email/password account
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      RegisterRequest  true  "Registration details"
// @Success      201      {object}  response.ApiResponse{data=UserResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      409      {object}  response.ApiResponse
// @Failure      500      {object}  response.ApiResponse
// @Router       /auth/register [post]
func RegisterHandler(userRepo repository.UserRepository, accountRepo repository.AccountRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		// 1. Email uniqueness check
		existing, _ := userRepo.GetByEmail(c.Request.Context(), req.Email)
		if existing != nil {
			response.Error(c, http.StatusConflict, "Email already registered", "EMAIL_EXISTS", "Email already registered", "email")
			return
		}

		// 2. Phone number uniqueness check (if provided)
		if req.PhoneNumber != "" {
			existingPhone, _ := userRepo.GetByPhoneNumber(c.Request.Context(), req.PhoneNumber)
			if existingPhone != nil {
				response.Error(c, http.StatusConflict, "Phone number already registered", "PHONE_EXISTS", "Phone number already registered", "phone_number")
				return
			}
		}

		// 3. Employee ID uniqueness check
		existingEmp, _ := userRepo.GetByEmployeeID(c.Request.Context(), req.EmployeeID)
		if existingEmp != nil {
			response.Error(c, http.StatusConflict, "Employee ID already exists", "EMPLOYEE_ID_EXISTS", "Employee ID already registered", "employee_id")
			return
		}

		// 4. Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			response.InternalError(c, "Failed to process password")
			return
		}
		hashedStr := string(hashedPassword)

		// 5. Create user (role defaults to "employee")
		user := &models.User{
			FullName:     req.FullName,
			PhoneNumber:  req.PhoneNumber,
			ContactEmail: req.Email,
			Role:         "employee",
			EmployeeID:   req.EmployeeID,
			IsActive:     true,
		}
		if err := userRepo.Create(c.Request.Context(), user); err != nil {
			response.InternalError(c, "Failed to create user")
			return
		}

		// 6. Create email‑based account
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

		// 7. Respond with new user
		response.Created(c, "Registration successful", UserResponse{
			ID:         user.ID,
			FullName:   user.FullName,
			Email:      user.ContactEmail,
			Role:       user.Role,
			EmployeeID: user.EmployeeID,
		})
	}
}

// LoginHandler godoc
// @Summary      Login
// @Description  Authenticate user and return a JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      LoginRequest  true  "Login credentials"
// @Success      200      {object}  response.ApiResponse{data=AuthResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      401      {object}  response.ApiResponse
// @Failure      500      {object}  response.ApiResponse
// @Router       /auth/login [post]
func LoginHandler(cfg *config.Config, userRepo repository.UserRepository, accountRepo repository.AccountRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		// Find user by email
		user, err := userRepo.GetByEmail(c.Request.Context(), req.Email)
		if err != nil || user == nil {
			response.Unauthorized(c, "Invalid email or password")
			return
		}
		if !user.IsActive {
			response.Unauthorized(c, "Account is inactive")
			return
		}

		// Get email account
		account, err := accountRepo.GetByUserAndProvider(c.Request.Context(), user.ID, "email")
		if err != nil || account == nil || account.PasswordHash == nil {
			response.Unauthorized(c, "Invalid email or password")
			return
		}

		// Compare password
		if err := bcrypt.CompareHashAndPassword([]byte(*account.PasswordHash), []byte(req.Password)); err != nil {
			response.Unauthorized(c, "Invalid email or password")
			return
		}

		// Generate JWT
		expiresAt := time.Now().Add(24 * time.Hour)
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id":     user.ID.String(),
			"role":        user.Role,
			"permissions": user.Permissions,
			"exp":         expiresAt.Unix(),
		})
		tokenString, err := token.SignedString([]byte(cfg.JWTSecret))
		if err != nil {
			response.InternalError(c, "Failed to generate token")
			return
		}

		response.Success(c, "Login successful", AuthResponse{
			Token: tokenString,
			User: UserResponse{
				ID:         user.ID,
				FullName:   user.FullName,
				Email:      user.ContactEmail,
				Role:       user.Role,
				EmployeeID: user.EmployeeID,
			},
			ExpiresAt: expiresAt.Unix(),
		})
	}
}

// ForgotPasswordHandler godoc
// @Summary      Request password reset
// @Description  Sends a password reset link to the user's email (stub)
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      object{email=string}  true  "Email address"
// @Success      200      {object}  response.ApiResponse
// @Failure      400      {object}  response.ApiResponse
// @Failure      500      {object}  response.ApiResponse
// @Router       /auth/forgot-password [post]
func ForgotPasswordHandler(userRepo repository.UserRepository, pwdRepo repository.PasswordResetTokenRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		response.Error(c, http.StatusNotImplemented, "Not implemented yet", "NOT_IMPLEMENTED", "Password reset not yet implemented", "")
	}
}

// ResetPasswordHandler godoc
// @Summary      Reset password
// @Description  Resets user password using a valid reset token (stub)
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      object{token=string,password=string}  true  "Reset token and new password"
// @Success      200      {object}  response.ApiResponse
// @Failure      400      {object}  response.ApiResponse
// @Failure      500      {object}  response.ApiResponse
// @Router       /auth/reset-password [post]
func ResetPasswordHandler(userRepo repository.UserRepository, pwdRepo repository.PasswordResetTokenRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		response.Error(c, http.StatusNotImplemented, "Not implemented yet", "NOT_IMPLEMENTED", "Password reset not yet implemented", "")
	}
}