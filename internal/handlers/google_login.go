package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"

	"gate_entry/internal/auth"

	"github.com/gin-gonic/gin"
)

// 🔐 Generate secure state
func generateState() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

func GoogleLoginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {

		state := generateState()

		// Store state in cookie (for CSRF protection)
		c.SetCookie(
			"oauth_state",
			state,
			300, // 5 minutes
			"/",
			"",
			false, // true in production
			true,  // httpOnly
		)

		url := auth.GetGoogleOAuthConfig().AuthCodeURL(state)

		c.Redirect(http.StatusTemporaryRedirect, url)
	}
}
