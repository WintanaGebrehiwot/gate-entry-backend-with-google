package main

import (
	"log"
	"os"

	"gate_entry/internal/config"
	"gate_entry/internal/database"
	"gate_entry/internal/handlers"
	"gate_entry/internal/middleware"
	"gate_entry/internal/repository"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// 2. Connect to database with GORM
	dbCfg := database.DefaultConfig(cfg.DatabaseURL)
	// Set log level based on environment
	if os.Getenv("ENV") == "production" {
		dbCfg.LogLevel = 2 // Silent in production
	} else {
		dbCfg.LogLevel = 3 // Info in development
	}

	db, err := database.Connect(dbCfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 3. Initialize repositories
	userRepo := repository.NewUserRepository(db)
	gateRepo := repository.NewGateRepository(db)
	deviceRepo := repository.NewDeviceRepository(db)
	visitorRepo := repository.NewVisitorRepository(db)
	visitRepo := repository.NewVisitRepository(db)
	accountRepo := repository.NewAccountRepository(db)                // <-- Uncommented
	scanEventRepo := repository.NewScanEventRepository(db)
	auditLogRepo := repository.NewAuditLogRepository(db)
	passwordResetRepo := repository.NewPasswordResetTokenRepository(db) // <-- Uncommented

	// 4. Setup Gin router
	router := gin.Default()
	router.SetTrustedProxies(nil)

	// Health check
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":  "Gate Access Control API is running",
			"status":   "success",
			"database": "connected",
		})
	})

	// 5. Public routes (no authentication required)
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", handlers.RegisterHandler(userRepo, accountRepo))
		authGroup.POST("/login", handlers.LoginHandler(cfg, userRepo, accountRepo))
		authGroup.POST("/forgot-password", handlers.ForgotPasswordHandler(userRepo, passwordResetRepo))
		authGroup.POST("/reset-password", handlers.ResetPasswordHandler(userRepo, passwordResetRepo))
	}

	// 6. Protected routes (require valid JWT)
	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(cfg, userRepo))
	{
		// Users
		protected.GET("/users/me", handlers.GetProfileHandler(userRepo))
		protected.PUT("/users/me", handlers.UpdateProfileHandler(userRepo))
		protected.GET("/users", handlers.ListUsersHandler(userRepo))
		protected.POST("/users", handlers.CreateUserHandler(userRepo))

		// Gates
		protected.GET("/gates", handlers.ListGatesHandler(gateRepo))
		protected.POST("/gates", handlers.CreateGateHandler(gateRepo))
		protected.GET("/gates/:id", handlers.GetGateHandler(gateRepo))
		protected.PUT("/gates/:id", handlers.UpdateGateHandler(gateRepo))
		protected.DELETE("/gates/:id", handlers.DeleteGateHandler(gateRepo))

		// Devices
		protected.GET("/devices", handlers.ListDevicesHandler(deviceRepo))
		protected.POST("/devices", handlers.RegisterDeviceHandler(deviceRepo))
		protected.GET("/devices/:id", handlers.GetDeviceHandler(deviceRepo))
		protected.PUT("/devices/:id", handlers.UpdateDeviceHandler(deviceRepo))
		protected.POST("/devices/:id/approve", handlers.ApproveDeviceHandler(deviceRepo, auditLogRepo))
		protected.POST("/devices/:id/reject", handlers.RejectDeviceHandler(deviceRepo, auditLogRepo))

		// Visitors
		protected.GET("/visitors", handlers.ListVisitorsHandler(visitorRepo))
		protected.POST("/visitors", handlers.CreateVisitorHandler(visitorRepo))
		protected.GET("/visitors/:id", handlers.GetVisitorHandler(visitorRepo))
		protected.PUT("/visitors/:id", handlers.UpdateVisitorHandler(visitorRepo))
		protected.POST("/visitors/:id/blacklist", handlers.BlacklistVisitorHandler(visitorRepo, auditLogRepo))

		// Visits
		protected.GET("/visits", handlers.ListVisitsHandler(visitRepo))
		protected.POST("/visits", handlers.CreateVisitHandler(visitRepo, visitorRepo))
		protected.GET("/visits/:id", handlers.GetVisitHandler(visitRepo))

		// Scan Events
		protected.POST("/scan", handlers.ProcessScanHandler(scanEventRepo, deviceRepo, userRepo, visitRepo))
		protected.GET("/scan-events", handlers.ListScanEventsHandler(scanEventRepo))

		// Audit Logs
		protected.GET("/audit-logs", handlers.ListAuditLogsHandler(auditLogRepo))
	}

	// 7. Middleware test route (for debugging)
	router.GET("/protected-test", middleware.AuthMiddleware(cfg, userRepo), func(c *gin.Context) {
		userID, _ := middleware.GetUserID(c)
		role, _ := middleware.GetUserRole(c)
		c.JSON(200, gin.H{
			"user_id": userID,
			"role":    role,
		})
	})

	// 8. Start server
	log.Printf("Server starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}