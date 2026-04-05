package handlers

import (
	"encoding/json"
	"fmt"
	"gate_entry/internal/auth"
	"gate_entry/internal/models"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 1. RegisterEmployee - POST /api/v1/auth/register
// Handles employee signup with mandatory domain validation.
func RegisterEmployee(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			FullName string `json:"full_name"`
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// Requirement: Only bank domain emails are allowed
		if !strings.HasSuffix(strings.ToLower(input.Email), "@bankdomain.com") {
			http.Error(w, "Registration restricted to @bankdomain.com emails", http.StatusForbidden)
			return
		}

		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

		user := models.User{
			FullName:     input.FullName,
			Email:        input.Email,
			PasswordHash: string(hashedPassword),
			RoleID:       3, // Defaulting to 'employee' role
		}

		if err := db.Create(&user).Error; err != nil {
			http.Error(w, "Email already registered", http.StatusConflict)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully"})
	}
}

// 2. LoginHandler - POST /api/v1/auth/login
// Authenticates users and prepares for JWT issuance[cite: 10, 40].
func LoginHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}

		var user models.User
		if err := db.Preload("Role").Where("email = ?", input.Email).First(&user).Error; err != nil {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		// Check password
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		// GENERATE TOKENS
		accessToken, refreshToken, err := auth.GenerateTokens(user.ID, user.Role.Name)
		if err != nil {
			http.Error(w, "Error generating tokens", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":       "Login successful",
			"access_token":  accessToken,
			"refresh_token": refreshToken,
			"user": map[string]interface{}{
				"id":        user.ID,
				"full_name": user.FullName,
				"role":      user.Role.Name,
			},
		})
	}
}

// 3. UploadProfilePhoto - POST /api/v1/auth/profile-photo
// Allows users to update their profile information with an image.
func UploadProfilePhoto(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Implementation for Phase 1 Profile management [cite: 34]
		// This would typically handle multipart/form-data for image uploads
		w.Write([]byte("Profile photo upload endpoint"))
	}
}

// 4. RefreshTokenHandler - POST /api/v1/auth/refresh
// Issues a new access token using a valid refresh token.
func RefreshTokenHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		// 1. Verify the refresh token
		token, err := jwt.Parse(input.RefreshToken, func(token *jwt.Token) (interface{}, error) {
			// Ensure signing method is HMAC
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		// 2. Safety Check: Is the token valid?
		if err != nil || !token.Valid {
			http.Error(w, "Invalid or expired refresh token", http.StatusUnauthorized)
			return
		}

		// 3. Extract Claims safely
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Invalid token claims", http.StatusUnauthorized)
			return
		}

		// 4. Handle sub as string or float64 safely
		var userID uint
		switch v := claims["sub"].(type) {
		case string:
			fmt.Sscanf(v, "%d", &userID)
		case float64:
			userID = uint(v)
		}

		// 5. Fetch user to verify they still exist/are active
		var user models.User
		if err := db.Preload("Role").First(&user, userID).Error; err != nil {
			http.Error(w, "User no longer exists", http.StatusUnauthorized)
			return
		}

		// 6. Rotate Tokens (Security best practice: issue a NEW refresh token too)
		newAT, newRT, err := auth.GenerateTokens(user.ID, user.Role.Name)
		if err != nil {
			http.Error(w, "Token generation failed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"access_token":  newAT,
			"refresh_token": newRT,
		})
	}
}
