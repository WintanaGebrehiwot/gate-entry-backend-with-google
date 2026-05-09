package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"gate_entry/internal/auth"
	"gate_entry/internal/config"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"

	"github.com/gin-gonic/gin"
)

func GoogleCallbackHandler(
	cfg *config.Config,
	accountRepo repository.AccountRepository,
	userRepo repository.UserRepository,
) gin.HandlerFunc {

	return func(c *gin.Context) {

		// ✅ Validate state (CSRF)
		state := c.Query("state")
		cookieState, err := c.Cookie("oauth_state")
		if err != nil || cookieState != state {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state"})
			return
		}

		code := c.Query("code")
		if code == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No code provided"})
			return
		}

		// ✅ Exchange code
		token, err := auth.GetGoogleOAuthConfig().Exchange(context.Background(), code)
		if err != nil {
			log.Println("OAuth error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Token exchange failed"})
			return
		}

		// ✅ Get Google user info
		client := auth.GetGoogleOAuthConfig().Client(context.Background(), token)

		resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
		if err != nil {
			log.Println("User info error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user info"})
			return
		}
		defer resp.Body.Close()

		var gUser map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&gUser); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid Google response"})
			return
		}

		googleID, ok1 := gUser["id"].(string)
		email, ok2 := gUser["email"].(string)
		name, _ := gUser["name"].(string)

		if !ok1 || !ok2 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Google data"})
			return
		}

		ctx := c.Request.Context()

		// ✅ 1. Check existing account
		account, err := accountRepo.GetByProvider(ctx, "google", googleID)
		if err != nil {
			log.Println("DB error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		var user *models.User

		if account != nil {
			// ✅ Existing Google user
			user, err = userRepo.GetByID(ctx, account.UserID)
			if err != nil || user == nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
				return
			}

		} else {

			// ✅ 2. Find user by email
			user, err = userRepo.GetByEmail(ctx, email)
			if err != nil {
				log.Println("DB error:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
				return
			}

			if user == nil {
				// ✅ 3. Create new user
				user = &models.User{
					FullName:     name,
					ContactEmail: email,
					Role:         "user",
				}

				err = userRepo.Create(ctx, user)
				if err != nil {
					log.Println("Create user error:", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
					return
				}
			}

			// ✅ 4. Link Google account
			account = &models.Account{
				UserID:         user.ID,
				Provider:       "google",
				ProviderUserID: googleID,
				Email:          email,
			}

			err = accountRepo.Create(ctx, account)
			if err != nil {
				log.Println("Create account error:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create account"})
				return
			}
		}

		// ✅ Generate JWT
		jwtToken, err := auth.GenerateJWT(user.ID, cfg.JWTSecret)
		if err != nil {
			log.Println("JWT error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "JWT failed"})
			return
		}

		// ✅ FINAL RESPONSE (NO COOKIE)
		c.JSON(http.StatusOK, gin.H{
			"message": "Login successful",
			"token":   jwtToken,
			"user": gin.H{
				"id":    user.ID,
				"email": user.ContactEmail,
				"name":  user.FullName,
			},
		})
	}
}
