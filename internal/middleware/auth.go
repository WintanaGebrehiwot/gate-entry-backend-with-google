package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// Define a custom type for context keys to avoid collisions
type contextKey string

const UserContextKey contextKey = "user"

// JWT Secret Key - In production, move this to your .env file
var jwtSecret = []byte("your_super_secret_bank_key")

// UserClaims defines the structure of the data stored inside the JWT
type UserClaims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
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
		bearerToken := strings.Split(authHeader, " ")
		if len(bearerToken) != 2 {
			http.Error(w, "Invalid token format", http.StatusUnauthorized)
			return
		}

		tokenString := bearerToken[1]
		claims := &UserClaims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Attach claims to the request context so handlers can check the user's Role
		ctx := context.WithValue(r.Context(), UserContextKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RoleBlock checks if the user's role matches the required roles for an endpoint
func RoleBlock(requiredRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(UserContextKey).(*UserClaims)
			if !ok {
				http.Error(w, "Could not retrieve user role", http.StatusInternalServerError)
				return
			}

			hasAccess := false
			for _, role := range requiredRoles {
				if claims.Role == role {
					hasAccess = true
					break
				}
			}

			if !hasAccess {
				http.Error(w, fmt.Sprintf("Access Denied: %v role required", requiredRoles), http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		}) // This closes the http.HandlerFunc
	} // This closes the anonymous return func(next)
}
