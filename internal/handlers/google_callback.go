package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"gate_entry/internal/auth"
	"gate_entry/internal/config"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"
	"gate_entry/types"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

// GoogleCallbackHandler handles the OAuth2 callback from Google
func GoogleCallbackHandler(
	cfg *config.Config,
	accountRepo repository.AccountRepository,
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Validate CSRF state
		state := c.Query("state")
		cookieState, err := c.Cookie("oauth_state")
		if err != nil || cookieState != state {
			response.Error(c, http.StatusBadRequest,
				"Invalid state parameter", "INVALID_STATE", "CSRF validation failed", "state")
			return
		}

		// 2. Get authorization code
		code := c.Query("code")
		if code == "" {
			response.Error(c, http.StatusBadRequest,
				"Authorization code required", "MISSING_CODE", "No code provided", "code")
			return
		}

		// 3. Exchange code for token
		token, err := auth.GetGoogleOAuthConfig().Exchange(context.Background(), code)
		if err != nil {
			log.Println("OAuth exchange error:", err)
			response.Error(c, http.StatusInternalServerError,
				"Token exchange failed", "TOKEN_EXCHANGE_FAILED", err.Error(), "")
			return
		}

		// 4. Fetch Google user info
		client := auth.GetGoogleOAuthConfig().Client(context.Background(), token)
		resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
		if err != nil {
			log.Println("User info error:", err)
			response.Error(c, http.StatusInternalServerError,
				"Failed to get user info", "USER_INFO_FAILED", err.Error(), "")
			return
		}
		defer resp.Body.Close()

		var gUser map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&gUser); err != nil {
			response.Error(c, http.StatusInternalServerError,
				"Invalid Google response", "INVALID_RESPONSE", err.Error(), "")
			return
		}

		googleID, ok1 := gUser["id"].(string)
		email, ok2 := gUser["email"].(string)
		name, _ := gUser["name"].(string)
		picture, _ := gUser["picture"].(string)

		if !ok1 || !ok2 {
			response.Error(c, http.StatusUnauthorized,
				"Invalid Google user data", "INVALID_GOOGLE_DATA",
				"Missing required user information", "")
			return
		}

		ctx := c.Request.Context()

		// 5. Check if Google account already linked
		account, err := accountRepo.GetByProvider(ctx, "google", googleID)
		if err != nil {
			log.Println("DB error (GetByProvider):", err)
			response.InternalError(c, "Database error")
			return
		}

		var user *models.User

		if account != nil {
			// Existing Google user
			user, err = userRepo.GetByID(ctx, account.UserID)
			if err != nil || user == nil {
				response.NotFound(c, "User not found")
				return
			}
		} else {
			// Try to find by email
			user, err = userRepo.GetByEmail(ctx, email)
			if err != nil {
				log.Println("DB error (GetByEmail):", err)
				response.InternalError(c, "Database error")
				return
			}

			if user == nil {
				// Create new user (no phone number)
				user = &models.User{
					FullName:        name,
					ContactEmail:    email,
					Role:            types.RoleEmployee,
					IsActive:        true,
					ProfilePhotoURL: picture,
					PhoneNumber:     nil,
					EmployeeID:      nil,
					NationalID:      nil,
				}
				if err := userRepo.Create(ctx, user); err != nil {
					log.Println("Create user error:", err)
					response.InternalError(c, "Failed to create user")
					return
				}
			}

			// Link Google account
			account = &models.Account{
				UserID:         user.ID,
				Provider:       "google",
				ProviderUserID: googleID,
				Email:          email,
			}
			if err := accountRepo.Create(ctx, account); err != nil {
				log.Println("Create account error:", err)
				response.InternalError(c, "Failed to create account")
				return
			}
		}

		// 6. Generate JWT access token
		accessExp := time.Now().Add(time.Duration(cfg.AccessTokenExpiryMin) * time.Minute)
		accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": user.ID.String(),
			"role":    user.Role,
			"exp":     accessExp.Unix(),
		})
		accessTokenString, err := accessToken.SignedString([]byte(cfg.JWTSecret))
		if err != nil {
			log.Println("JWT signing error:", err)
			response.InternalError(c, "Failed to generate access token")
			return
		}

		// 7. Create session with refresh token (use generateRefreshToken from auth.go)
		refreshToken := generateRefreshToken() // defined in auth.go
		session := &models.Session{
			UserID:       user.ID,
			RefreshToken: refreshToken,
			DeviceInfo:   nil,
			IPAddress:    nil,
			ExpiresAt:    time.Now().Add(time.Duration(cfg.RefreshTokenExpiryDay) * 24 * time.Hour),
		}
		if err := sessionRepo.Create(ctx, session); err != nil {
			log.Println("Session create error:", err)
			response.InternalError(c, "Failed to create session")
			return
		}

		// 8. Return consistent response (userToResponse from user.go)
		response.Success(c, "Login successful", gin.H{
			"access_token":  accessTokenString,
			"refresh_token": refreshToken,
			"user":          userToResponse(user),
			"expires_at":    accessExp.Unix(),
		})
	}
}