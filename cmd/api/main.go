package main

import (
	"log"
	"os"

	"gate_entry/internal/config"
	"gate_entry/internal/database"
	"gate_entry/internal/handlers"
	"gate_entry/internal/middleware"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func main() {
	// 1. Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// 2. Connect to database with GORM
	dbCfg := database.DefaultConfig(cfg.DatabaseURL)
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
	accountRepo := repository.NewAccountRepository(db)
	scanEventRepo := repository.NewScanEventRepository(db)
	auditLogRepo := repository.NewAuditLogRepository(db)
	passwordResetRepo := repository.NewPasswordResetTokenRepository(db)

	// 4. Setup Gin router
	router := gin.Default()
	router.SetTrustedProxies(nil)

	// 🌐 Global middleware: Request ID for all routes
	router.Use(RequestIDMiddleware())

	// Health check (public)
	router.GET("/", healthCheckHandler(db))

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

	// 7. Middleware test route (protected)
	router.GET("/protected-test", middleware.AuthMiddleware(cfg, userRepo), protectedTestHandler())

	// 8. Start server
	log.Printf("Server starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// RequestIDMiddleware generates a unique request ID for every request.
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := uuid.New().String()
		c.Set(middleware.ContextRequestIDKey, requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// healthCheckHandler returns a consistent health check response.
func healthCheckHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := "connected"
		sqlDB, err := db.DB()
		if err != nil {
			status = "error"
		} else if err := sqlDB.Ping(); err != nil {
			status = "disconnected"
		}
		response.Success(c, "Gate Access Control API is running", gin.H{
			"status":   "success",
			"database": status,
		})
	}
}

// protectedTestHandler for debugging auth middleware.
func protectedTestHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := middleware.GetUserID(c)
		role, _ := middleware.GetUserRole(c)
		response.Success(c, "Protected test endpoint", gin.H{
			"user_id": userID,
			"role":    role,
		})
	}
}