package middleware

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// Define a custom type for context keys to avoid collisions
type contextKey string

const UserContextKey contextKey = "user_claims"

// UserClaims defines the structure of the data stored inside the JWT.
// Ensure this matches exactly with the struct used in your internal/auth/jwt.go
type UserClaims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// getSecret retrieves the JWT secret from the environment.
func getSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// Fallback for development only; in production, this should log a fatal error.
		return []byte("your_super_secret_bank_key")
	}
	return []byte(secret)
}

// AuthMiddleware validates the token and attaches user info to the request context
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		// Expected format: "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Invalid token format. Use 'Bearer <token>'", http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]
		claims := &UserClaims{}

		// Parse the token with our claims structure
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			// Verify the signing method is HMAC
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return getSecret(), nil
		})

		if err != nil || !token.Valid {
			// Log the actual error to the Docker console for debugging
			fmt.Printf("JWT Verification Failed: %v\n", err)
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Attach claims to the request context
		ctx := context.WithValue(r.Context(), UserContextKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RoleBlock checks if the user's role matches the required roles for an endpoint
func RoleBlock(requiredRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Retrieve claims from context
			claims, ok := r.Context().Value(UserContextKey).(*UserClaims)
			if !ok {
				http.Error(w, "Unauthorized: No user identity found", http.StatusUnauthorized)
				return
			}

			// Check if user's role is in the allowed list
			hasAccess := false
			for _, role := range requiredRoles {
				if strings.ToLower(claims.Role) == strings.ToLower(role) {
					hasAccess = true
					break
				}
			}

			if !hasAccess {
				msg := fmt.Sprintf("Access Denied: Required roles %v", requiredRoles)
				http.Error(w, msg, http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
