package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	// External Router
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware" // Chi's built-in middlewares

	// Internal modules
	"gate_entry/internal/handlers"
	customMiddleware "gate_entry/internal/middleware" // Renamed to avoid collision with Chi
	"gate_entry/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// 1. Database Configuration
	dsn := "postgres://" + os.Getenv("DB_USER") + ":" + os.Getenv("DB_PASSWORD") + "@" + os.Getenv("DB_HOST") + ":" + os.Getenv("DB_PORT") + "/" + os.Getenv("DB_NAME") + "?sslmode=disable"
	log.Print("DB Info: ", dsn)
	var db *gorm.DB
	var err error

	// 2. Connection Retry Logic
	for i := 0; i < 10; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err == nil {
			break
		}
		log.Printf("Waiting for DB... (attempt %d/10)", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	// 3. Database Migration
	log.Println("Syncing database schema...")
	db.AutoMigrate(
		&models.Role{}, &models.User{}, &models.Gate{},
		&models.Device{}, &models.Guard{}, &models.MovementLog{},
		&models.UnauthorizedScan{}, &models.AuditLog{},
	)

	// 4. Initialize Router
	r := chi.NewRouter()

	// 5. Global Middleware
	r.Use(middleware.Logger)    // Log every request to terminal
	r.Use(middleware.Recoverer) // Prevent server crashes on panic
	r.Use(middleware.Timeout(60 * time.Second))

	// 6. API ROUTES
	r.Route("/api/v1", func(r chi.Router) {

		// --- A. Public & Seed Routes ---
		r.Post("/seed/essential", handlers.SeedEssentialData(db))
		r.Post("/seed/test-data", handlers.SeedTestData(db))
		r.Post("/auth/register", handlers.RegisterEmployee(db))
		r.Post("/auth/login", handlers.LoginHandler(db))
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "Gate Entry System Backend: Operational")
		})

		// --- B. Employee Routes (JWT Protected) ---
		r.Group(func(r chi.Router) {
			r.Use(customMiddleware.AuthMiddleware)
			r.Post("/devices/register", handlers.RegisterDevice(db))
			r.Get("/devices/status/{id}", handlers.GetDeviceStatus(db)) // Clean URL parameter!
		})

		// --- C. Admin & Security Manager Routes (JWT + RBAC) ---
		r.Group(func(r chi.Router) {
			r.Use(customMiddleware.AuthMiddleware)
			r.Use(customMiddleware.RoleBlock("admin", "security_manager"))

			r.Get("/admin/pending", handlers.GetPendingDevices(db))
			r.Post("/admin/review", handlers.ReviewDevice(db))
			r.Put("/admin/guards/active", handlers.ToggleGuardStatus(db))
			r.Get("/admin/metrics", handlers.GetDashboardStats(db))
			r.Get("/admin/audit-logs", handlers.GetAuditLogs(db))
		})

		// --- D. Guard & Scanner Routes (JWT + Guard Role) ---
		r.Group(func(r chi.Router) {
			// Public registration for demo, or move to Admin group for production
			r.Post("/guards/register", handlers.RegisterGuard(db))

			r.Group(func(r chi.Router) {
				r.Use(customMiddleware.AuthMiddleware)
				r.Use(customMiddleware.RoleBlock("guard", "admin"))
				r.Post("/scan/verify", handlers.VerifyQR(db))
				r.Post("/scan/log", handlers.LogMovement(db))
			})
		})
	})

	// 7. Start Server
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Gate Entry System running on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal("Server failed: ", err)
	}
}
