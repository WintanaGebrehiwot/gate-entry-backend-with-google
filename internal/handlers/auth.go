package handlers

import (
	"net/http"
	"time"

	"gate_entry/internal/config"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	FullName     string `json:"full_name" binding:"required"`
	Email        string `json:"email" binding:"required,email"`
	Password     string `json:"password" binding:"required,min=6"`
	PhoneNumber  string `json:"phone_number"`
	EmployeeID   string `json:"employee_id" binding:"required"`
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
	ID          uuid.UUID `json:"id"`
	FullName    string    `json:"full_name"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	EmployeeID  string    `json:"employee_id"`
}

// RegisterHandler creates a new user with role "employee" and an email/password account.
func RegisterHandler(userRepo repository.UserRepository, accountRepo repository.AccountRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Check if email already exists
		existing, _ := userRepo.GetByEmail(c.Request.Context(), req.Email)
		if existing != nil {
			c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
			return
		}

		// Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}
		hashedStr := string(hashedPassword)

		// Create user (default role = "employee")
		user := &models.User{
			FullName:     req.FullName,
			PhoneNumber:  req.PhoneNumber,
			ContactEmail: req.Email,
			Role:         "employee",
			EmployeeID:   req.EmployeeID,
			IsActive:     true,
		}
		if err := userRepo.Create(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		// Create account (provider = "email")
		account := &models.Account{
			UserID:         user.ID,
			Provider:       "email",
			ProviderUserID: user.ID.String(),
			Email:          req.Email,
			PasswordHash:   &hashedStr,
		}
		if err := accountRepo.Create(c.Request.Context(), account); err != nil {
			// Rollback user creation? In production, use a transaction.
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create account"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Registration successful",
			"user": UserResponse{
				ID:         user.ID,
				FullName:   user.FullName,
				Email:      user.ContactEmail,
				Role:       user.Role,
				EmployeeID: user.EmployeeID,
			},
		})
	}
}

// LoginHandler authenticates a user and returns a JWT.
func LoginHandler(cfg *config.Config, userRepo repository.UserRepository, accountRepo repository.AccountRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Find user by email
		user, err := userRepo.GetByEmail(c.Request.Context(), req.Email)
		if err != nil || user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}
		if !user.IsActive {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Account is inactive"})
			return
		}

		// Get email account
		account, err := accountRepo.GetByUserAndProvider(c.Request.Context(), user.ID, "email")
		if err != nil || account == nil || account.PasswordHash == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}

		// Compare password
		if err := bcrypt.CompareHashAndPassword([]byte(*account.PasswordHash), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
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
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, AuthResponse{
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

// ForgotPasswordHandler initiates password reset (stub).
func ForgotPasswordHandler(userRepo repository.UserRepository, pwdRepo repository.PasswordResetTokenRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "Not implemented yet"})
	}
}

// ResetPasswordHandler resets password using token (stub).
func ResetPasswordHandler(userRepo repository.UserRepository, pwdRepo repository.PasswordResetTokenRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "Not implemented yet"})
	}
}