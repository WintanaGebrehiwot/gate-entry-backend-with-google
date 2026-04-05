package handlers

import (
	"gate_entry/internal/models"
	"net/http"

	"gorm.io/gorm"
)

// SeedEssentialData populates lookup tables like roles and gates
func SeedEssentialData(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Seed Roles (Phase 1: Setup & Auth) [cite: 34]
		roles := []models.Role{
			{ID: 1, Name: "admin"},
			{ID: 2, Name: "security_manager"},
			{ID: 3, Name: "employee"},
			{ID: 4, Name: "guard"}, // Ensure the comma is here
		}

		if err := db.Save(&roles).Error; err != nil {
			http.Error(w, "Failed to seed roles: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// 2. Seed Gates (Phase 2: Core Entities) [cite: 34]
		gates := []models.Gate{
			{Name: "Main Entrance East", Description: "Primary staff entry"},
			{Name: "South Cargo Gate", Description: "Logistics and heavy equipment"}, // Ensure the comma is here
		}

		if err := db.Save(&gates).Error; err != nil {
			http.Error(w, "Failed to seed gates: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Essential lookup data (Roles & Gates) seeded successfully"))
	}
}

// SeedTestUsers creates initial accounts for testing different portals [cite: 6]
func SeedTestUsers(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Create a Test Admin for the Admin Portal [cite: 31]
		admin := models.User{
			FullName:     "System Administrator",
			Email:        "admin@bankdomain.com",
			PasswordHash: "hashed_password", // Placeholder: Phase 1 requires JWT/Bcrypt [cite: 3, 34]
			RoleID:       1,
		}
		db.FirstOrCreate(&admin, models.User{Email: admin.Email})

		// Create a Test Guard for the Mobile Scanner App [cite: 19]
		guardUser := models.User{
			FullName:     "John Guard",
			Email:        "guard1@bankdomain.com",
			PasswordHash: "hashed_password",
			RoleID:       4,
		}
		db.FirstOrCreate(&guardUser, models.User{Email: guardUser.Email})

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Test users created: Admin and Guard"))
	}
}

// SeedTestData handles POST /api/v1/seed/test-data
func SeedTestData(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Implement logic to create dummy users/guards
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "Test data seeding logic not yet implemented"}`))
	}
}
