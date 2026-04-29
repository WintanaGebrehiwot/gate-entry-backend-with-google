package handlers

import (
	"crypto/rand"
	"encoding/hex"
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

// --- Request / Response types (unchanged) ---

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

type UserResponse struct {
	ID         uuid.UUID `json:"id"`
	FullName   string    `json:"full_name"`
	Email      string    `json:"email"`
	Role       string    `json:"role"`
	EmployeeID string    `json:"employee_id"`
}

// --- Handler functions ---

// RegisterHandler (unchanged, kept for completeness)
// @Summary Register a new employee
// @Description Creates a user account with role "employee" and an email/password account
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration details"
// @Success 201 {object} response.ApiResponse{data=UserResponse}
// @Failure 400 {object} response.ApiResponse
// @Failure 409 {object} response.ApiResponse
// @Failure 500 {object} response.ApiResponse
// @Router /auth/register [post]
func RegisterHandler(userRepo repository.UserRepository, accountRepo repository.AccountRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		// 1. Email uniqueness
		existing, _ := userRepo.GetByEmail(c.Request.Context(), req.Email)
		if existing != nil {
			response.Error(c, http.StatusConflict, "Email already registered", "EMAIL_EXISTS", "Email already registered", "email")
			return
		}

		// 2. Phone uniqueness (if provided)
		if req.PhoneNumber != "" {
			existingPhone, _ := userRepo.GetByPhoneNumber(c.Request.Context(), req.PhoneNumber)
			if existingPhone != nil {
				response.Error(c, http.StatusConflict, "Phone number already registered", "PHONE_EXISTS", "Phone number already registered", "phone_number")
				return
			}
		}

		// 3. Employee ID uniqueness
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

		// 5. Create user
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

		// 6. Create email account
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

		response.Created(c, "Registration successful", UserResponse{
			ID:         user.ID,
			FullName:   user.FullName,
			Email:      user.ContactEmail,
			Role:       user.Role,
			EmployeeID: user.EmployeeID,
		})
	}
}

// LoginHandler (updated with refresh token & session)
// @Summary Login
// @Description Authenticate user and return access/refresh tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} response.ApiResponse
// @Failure 400 {object} response.ApiResponse
// @Failure 401 {object} response.ApiResponse
// @Failure 500 {object} response.ApiResponse
// @Router /auth/login [post]
func LoginHandler(cfg *config.Config, userRepo repository.UserRepository, accountRepo repository.AccountRepository, sessionRepo repository.SessionRepository) gin.HandlerFunc {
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

		// --- Generate short‑lived access token ---
		accessExp := time.Now().Add(time.Duration(cfg.AccessTokenExpiryMin) * time.Minute)
		accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id":     user.ID.String(),
			"role":        user.Role,
			"permissions": user.Permissions,
			"exp":         accessExp.Unix(),
		})
		accessTokenString, err := accessToken.SignedString([]byte(cfg.JWTSecret))
		if err != nil {
			response.InternalError(c, "Failed to generate access token")
			return
		}

		// --- Generate opaque refresh token and session ---
		refreshToken := generateRefreshToken()
		deviceInfo := c.GetHeader("User-Agent")
		clientIP := c.ClientIP()

		session := &models.Session{
			UserID:       user.ID,
			RefreshToken: refreshToken,
			DeviceInfo:   &deviceInfo,
			IPAddress:    &clientIP,
			ExpiresAt:    time.Now().Add(time.Duration(cfg.RefreshTokenExpiryDay) * 24 * time.Hour),
		}
		if err := sessionRepo.Create(c.Request.Context(), session); err != nil {
			response.InternalError(c, "Failed to create session")
			return
		}

		response.Success(c, "Login successful", gin.H{
			"access_token":  accessTokenString,
			"refresh_token": refreshToken,
			"user": UserResponse{
				ID:         user.ID,
				FullName:   user.FullName,
				Email:      user.ContactEmail,
				Role:       user.Role,
				EmployeeID: user.EmployeeID,
			},
			"expires_at": accessExp.Unix(),
		})
	}
}

// RefreshTokenHandler issues a new access token and rotates the refresh token.
// @Summary Refresh tokens
// @Description Use a valid refresh token to get new access and refresh tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{refresh_token=string} true "Refresh token"
// @Success 200 {object} response.ApiResponse
// @Failure 400 {object} response.ApiResponse
// @Failure 401 {object} response.ApiResponse
// @Router /auth/refresh [post]
func RefreshTokenHandler(cfg *config.Config, userRepo repository.UserRepository, sessionRepo repository.SessionRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			RefreshToken string `json:"refresh_token" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		// Look up valid session
		session, err := sessionRepo.GetByRefreshToken(c.Request.Context(), req.RefreshToken)
		if err != nil {
			response.Unauthorized(c, "Invalid or expired refresh token")
			return
		}

		// Ensure user is still active
		user, err := userRepo.GetByID(c.Request.Context(), session.UserID)
		if err != nil || user == nil || !user.IsActive {
			response.Unauthorized(c, "User account inactive or deleted")
			return
		}

		// Rotate: revoke old session, create new one
		if err := sessionRepo.RevokeSession(c.Request.Context(), session.RefreshToken); err != nil {
			response.InternalError(c, "Token rotation failed")
			return
		}

		newRefresh := generateRefreshToken()
		newSession := &models.Session{
			UserID:       user.ID,
			RefreshToken: newRefresh,
			DeviceInfo:   session.DeviceInfo,
			IPAddress:    session.IPAddress,
			ExpiresAt:    session.ExpiresAt, // keep same absolute expiry window
		}
		if err := sessionRepo.Create(c.Request.Context(), newSession); err != nil {
			response.InternalError(c, "Failed to create new session")
			return
		}

		// New access token
		accessExp := time.Now().Add(time.Duration(cfg.AccessTokenExpiryMin) * time.Minute)
		accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id":     user.ID.String(),
			"role":        user.Role,
			"permissions": user.Permissions,
			"exp":         accessExp.Unix(),
		})
		accessTokenString, _ := accessToken.SignedString([]byte(cfg.JWTSecret))

		response.Success(c, "Token refreshed", gin.H{
			"access_token":  accessTokenString,
			"refresh_token": newRefresh,
			"expires_at":    accessExp.Unix(),
		})
	}
}

// LogoutHandler invalidates the given refresh token (single session logout).
// @Summary Logout
// @Description Revoke the refresh token and end the associated session
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{refresh_token=string} true "Refresh token"
// @Success 200 {object} response.ApiResponse
// @Failure 400 {object} response.ApiResponse
// @Router /auth/logout [post]
func LogoutHandler(sessionRepo repository.SessionRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			RefreshToken string `json:"refresh_token" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}
		err := sessionRepo.RevokeSession(c.Request.Context(), req.RefreshToken)
		if err != nil {
			response.InternalError(c, "Logout failed")
			return
		}
		response.Success(c, "Logged out successfully", nil)
	}
}

// ForgotPasswordHandler (stub, unchanged)
func ForgotPasswordHandler(userRepo repository.UserRepository, pwdRepo repository.PasswordResetTokenRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		response.Error(c, http.StatusNotImplemented, "Not implemented yet", "NOT_IMPLEMENTED", "Password reset not yet implemented", "")
	}
}

// ResetPasswordHandler (stub, unchanged)
func ResetPasswordHandler(userRepo repository.UserRepository, pwdRepo repository.PasswordResetTokenRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		response.Error(c, http.StatusNotImplemented, "Not implemented yet", "NOT_IMPLEMENTED", "Password reset not yet implemented", "")
	}
}

// --- Helpers ---

func generateRefreshToken() string {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		// Fallback to a UUID if random fails (better than panic)
		return uuid.New().String()
	}
	return hex.EncodeToString(b)
}