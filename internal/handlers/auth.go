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

// ------- Request / Response types -------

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

// ------- Handlers -------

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

		// Email uniqueness
		existing, _ := userRepo.GetByEmail(c.Request.Context(), req.Email)
		if existing != nil {
			response.Error(c, http.StatusConflict, "Email already registered", "EMAIL_EXISTS", "Email already registered", "email")
			return
		}

		// Phone uniqueness (optional)
		if req.PhoneNumber != "" {
			existingPhone, _ := userRepo.GetByPhoneNumber(c.Request.Context(), req.PhoneNumber)
			if existingPhone != nil {
				response.Error(c, http.StatusConflict, "Phone number already registered", "PHONE_EXISTS", "Phone number already registered", "phone_number")
				return
			}
		}

		// Employee ID uniqueness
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

		// Create user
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

		// Create account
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

// LoginHandler godoc
// @Summary      Login
// @Description  Authenticate user and return an access token + set refresh token as HttpOnly cookie
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      LoginRequest  true  "Login credentials"
// @Success      200      {object}  response.ApiResponse{data=object{access_token=string,user=UserResponse,expires_at=int}}
// @Failure      400      {object}  response.ApiResponse
// @Failure      401      {object}  response.ApiResponse
// @Failure      500      {object}  response.ApiResponse
// @Router       /auth/login [post]
func LoginHandler(cfg *config.Config, userRepo repository.UserRepository, accountRepo repository.AccountRepository, sessionRepo repository.SessionRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		user, err := userRepo.GetByEmail(c.Request.Context(), req.Email)
		if err != nil || user == nil {
			response.Unauthorized(c, "Invalid email or password")
			return
		}
		if !user.IsActive {
			response.Unauthorized(c, "Account is inactive")
			return
		}

		account, err := accountRepo.GetByUserAndProvider(c.Request.Context(), user.ID, "email")
		if err != nil || account == nil || account.PasswordHash == nil {
			response.Unauthorized(c, "Invalid email or password")
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(*account.PasswordHash), []byte(req.Password)); err != nil {
			response.Unauthorized(c, "Invalid email or password")
			return
		}

		// --- Generate access token ---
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

		// --- Generate refresh token & session ---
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

		// --- Set refresh token cookie ---
		maxAge := cfg.RefreshTokenExpiryDay * 86400
		c.SetCookie(
			"refresh_token",
			refreshToken,
			maxAge,
			"/auth",
			"",
			cfg.SecureCookie,
			true,
		)
		c.SetSameSite(http.SameSiteStrictMode)

		response.Success(c, "Login successful", gin.H{
			"access_token": accessTokenString,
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

// RefreshTokenHandler godoc
// @Summary      Refresh tokens
// @Description  Uses the refresh token cookie to issue a new access token and rotate the refresh token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  response.ApiResponse{data=object{access_token=string,expires_at=int}}
// @Failure      401  {object}  response.ApiResponse
// @Failure      500  {object}  response.ApiResponse
// @Router       /auth/refresh [post]
func RefreshTokenHandler(cfg *config.Config, userRepo repository.UserRepository, sessionRepo repository.SessionRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Read refresh token from cookie
		refreshToken, err := c.Cookie("refresh_token")
		if err != nil {
			response.Unauthorized(c, "Missing refresh token")
			return
		}

		session, err := sessionRepo.GetByRefreshToken(c.Request.Context(), refreshToken)
		if err != nil {
			response.Unauthorized(c, "Invalid or expired refresh token")
			return
		}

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
			ExpiresAt:    session.ExpiresAt,
		}
		if err := sessionRepo.Create(c.Request.Context(), newSession); err != nil {
			response.InternalError(c, "Failed to create new session")
			return
		}

		// Set new refresh token cookie
		maxAge := int(time.Until(newSession.ExpiresAt).Seconds())
		if maxAge < 0 {
			maxAge = 0
		}
		c.SetCookie(
			"refresh_token",
			newRefresh,
			maxAge,
			"/auth",
			"",
			cfg.SecureCookie,
			true,
		)
		c.SetSameSite(http.SameSiteStrictMode)

		// Generate new access token
		accessExp := time.Now().Add(time.Duration(cfg.AccessTokenExpiryMin) * time.Minute)
		accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id":     user.ID.String(),
			"role":        user.Role,
			"permissions": user.Permissions,
			"exp":         accessExp.Unix(),
		})
		accessTokenString, _ := accessToken.SignedString([]byte(cfg.JWTSecret))

		response.Success(c, "Token refreshed", gin.H{
			"access_token": accessTokenString,
			"expires_at":   accessExp.Unix(),
		})
	}
}

// LogoutHandler godoc
// @Summary      Logout
// @Description  Revokes the refresh token cookie and ends the associated session
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  response.ApiResponse
// @Failure      500  {object}  response.ApiResponse
// @Router       /auth/logout [post]
func LogoutHandler(sessionRepo repository.SessionRepository, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		refreshToken, err := c.Cookie("refresh_token")
		if err != nil {
			// No cookie present – nothing to do
			response.Success(c, "Logged out", nil)
			return
		}

		_ = sessionRepo.RevokeSession(c.Request.Context(), refreshToken)

		// Clear the cookie by setting max age = -1
		c.SetCookie(
			"refresh_token",
			"",
			-1,
			"/auth",
			"",
			cfg.SecureCookie,
			true,
		)
		c.SetSameSite(http.SameSiteStrictMode)

		response.Success(c, "Logged out successfully", nil)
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

// ------- Helpers -------

func generateRefreshToken() string {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return uuid.New().String()
	}
	return hex.EncodeToString(b)
}
