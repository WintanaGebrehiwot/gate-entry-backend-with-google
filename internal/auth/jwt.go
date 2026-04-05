package auth

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims defines the structure of the data stored inside the JWT
type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// getSecret helper to ensure we always get the latest env value
func getSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// This MUST match the fallback in your middleware exactly
		return []byte("your_super_secret_bank_key")
	}
	return []byte(secret)
}

// GenerateTokens creates both an access token and a refresh token
func GenerateTokens(userID uint, role string) (string, string, error) {
	secret := getSecret()

	// 1. Access Token (expires in 15 minutes)
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})

	at, err := accessToken.SignedString(secret)
	if err != nil {
		return "", "", err
	}

	// 2. Refresh Token (expires in 7 days)
	// Improved: Use fmt.Sprint to avoid weird rune-to-string conversion issues
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   fmt.Sprintf("%d", userID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	})

	rt, err := refreshToken.SignedString(secret)

	return at, rt, err
}
