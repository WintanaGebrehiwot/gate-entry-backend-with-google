package main

import (
	"log"
	"os"
	"time"

	"gate_entry/internal/config"
	"gate_entry/internal/database"
	"gate_entry/internal/handlers"
	"gate_entry/internal/middleware"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"
	"gate_entry/types"

	"github.com/joho/godotenv"

	// Swagger
	_ "gate_entry/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"gorm.io/gorm"
)

// @title Gate Entry API
// @version 1.0
// @description Gate access control backend API

// @contact.name API Support
// @contact.email support@example.com

// @license.name MIT

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	dir, _ := os.Getwd()
	log.Println("WORKING DIR:", dir)

	files, _ := os.ReadDir(".")
	for _, f := range files {
		log.Println("FILE:", f.Name())
	}

	err := godotenv.Overload()
	if err != nil {
		log.Println("❌ Failed to load .env:", err)
	} else {
		log.Println("✅ .env loaded")
	}
	log.Println("ENV GOOGLE_CLIENT_ID:", os.Getenv("GOOGLE_CLIENT_ID"))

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
	sessionRepo := repository.NewSessionRepository(db)
	scheduleRepo := repository.NewScheduleRepository(db)

	// 4. Setup Gin router
	router := gin.Default()
	router.SetTrustedProxies(nil)

	// Serve static files (uploaded images)
	router.Static("/uploads", "./uploads")

	// CORS middleware – AllowCredentials must be true for cookies
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
		},
		ExposeHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: true, // required for cookies
		MaxAge:           12 * time.Hour,
	}))

	// Swagger UI route
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Global middleware: Request ID
	router.Use(middleware.RequestIDMiddleware())

	// Health check (public)
	router.GET("/health", healthCheckHandler(db))

	// 5. Public routes (no authentication)
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", handlers.RegisterHandler(userRepo, accountRepo, visitorRepo))
		authGroup.POST("/login", handlers.LoginHandler(cfg, userRepo, accountRepo, sessionRepo))
		authGroup.POST("/refresh", handlers.RefreshTokenHandler(cfg, userRepo, sessionRepo))
		authGroup.POST("/logout", handlers.LogoutHandler(sessionRepo))
		authGroup.POST("/forgot-password", handlers.ForgotPasswordHandler(userRepo, passwordResetRepo))
		authGroup.POST("/reset-password", handlers.ResetPasswordHandler(userRepo, passwordResetRepo))
		authGroup.GET("/google/login", handlers.GoogleLoginHandler())
		// ✅ Pass sessionRepo to GoogleCallbackHandler
		authGroup.GET("/google/callback", handlers.GoogleCallbackHandler(cfg, accountRepo, userRepo, sessionRepo))
	}

	// 6. Protected routes (require valid JWT)
	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(cfg, userRepo))
	{
		// ---------- Profile (all authenticated) ----------
		protected.GET("/users/me", handlers.GetProfileHandler(userRepo))
		protected.PUT("/users/me", handlers.UpdateProfileHandler(userRepo))
		protected.PATCH("/users/me", handlers.PatchProfileHandler(userRepo, accountRepo))
		protected.GET("/users/me/devices", handlers.GetMyDevicesHandler(deviceRepo))

		// ---------- User Management (admin only) ----------
		protected.GET("/users", middleware.RequireRole("admin"), handlers.ListUsersHandler(userRepo))
		protected.POST("/users", middleware.RequireRole("admin"), handlers.CreateUserHandler(userRepo, accountRepo, visitorRepo))
		protected.GET("/users/:id", middleware.RequireRole("admin"), handlers.GetUserHandler(userRepo))
		protected.PUT("/users/:id", middleware.RequireRole("admin"), handlers.UpdateUserHandler(userRepo))
		protected.PATCH("/users/:id", middleware.RequireRole("admin"), handlers.PatchUserHandler(userRepo))
		protected.POST("/users/:id/promote", middleware.RequireRole("admin"), handlers.PromoteUserHandler(userRepo, auditLogRepo))
		protected.POST("/users/:id/deactivate", middleware.RequireRole("admin"), handlers.DeactivateUserHandler(userRepo, auditLogRepo))

		// ---------- Permissions Management ----------
		protected.GET("/users/:id/permissions", middleware.RequirePermission(types.PermManageUsers), handlers.GetUserPermissionsHandler(userRepo))
		protected.PUT("/users/:id/permissions", middleware.RequireRole("admin"), handlers.UpdateUserPermissionsHandler(userRepo))

		// ---------- Gates ----------
		protected.GET("/gates", handlers.ListGatesHandler(gateRepo))
		protected.POST("/gates", middleware.RequireRole("admin"), handlers.CreateGateHandler(gateRepo))
		protected.GET("/gates/:id", handlers.GetGateHandler(gateRepo))
		protected.PUT("/gates/:id", middleware.RequireRole("admin"), handlers.UpdateGateHandler(gateRepo))
		protected.PATCH("/gates/:id", middleware.RequireRole("admin"), handlers.PatchGateHandler(gateRepo))
		protected.DELETE("/gates/:id", middleware.RequireRole("admin"), handlers.DeleteGateHandler(gateRepo))

		// ---------- Devices ----------
		protected.GET("/devices", handlers.ListDevicesHandler(deviceRepo))
		protected.GET("/devices/pending", middleware.RequireRole("admin", "security_manager"), handlers.ListPendingDevicesHandler(deviceRepo))
		protected.POST("/devices", handlers.RegisterDeviceHandler(deviceRepo, cfg))
		protected.GET("/devices/:id", handlers.GetDeviceHandler(deviceRepo))
		protected.PUT("/devices/:id", middleware.RequireRole("admin"), handlers.UpdateDeviceHandler(deviceRepo))
		protected.PATCH("/devices/:id", handlers.PatchDeviceHandler(deviceRepo))
		protected.POST("/devices/:id/approve", middleware.RequireRole("admin", "security_manager"), handlers.ApproveDeviceHandler(deviceRepo, auditLogRepo))
		protected.POST("/devices/:id/reject", middleware.RequireRole("admin", "security_manager"), handlers.RejectDeviceHandler(deviceRepo, auditLogRepo))
		protected.GET("/devices/:id/sticker", middleware.RequireRole("admin"), handlers.GenerateStickerHandler(deviceRepo))

		// ---------- Visitors (guards and admins only) ----------
		visitorGroup := protected.Group("/visitors")
		visitorGroup.Use(middleware.RequireRole("guard", "admin"))
		{
			visitorGroup.GET("", handlers.ListVisitorsHandler(visitorRepo))
			visitorGroup.POST("", handlers.CreateVisitorHandler(visitorRepo, userRepo))
			visitorGroup.GET("/:id", handlers.GetVisitorHandler(visitorRepo))
			visitorGroup.PUT("/:id", handlers.UpdateVisitorHandler(visitorRepo, userRepo))
			visitorGroup.PATCH("/:id", handlers.PatchVisitorHandler(visitorRepo, userRepo))
			visitorGroup.POST("/:id/blacklist", middleware.RequireRole("admin", "security_manager"), handlers.BlacklistVisitorHandler(visitorRepo, auditLogRepo))
		}

		// ---------- Visits (guards and admins only) ----------
		visitGroup := protected.Group("/visits")
		visitGroup.Use(middleware.RequireRole("guard", "admin"))
		{
			visitGroup.GET("", handlers.ListVisitsHandler(visitRepo))
			visitGroup.POST("", handlers.CreateVisitHandler(visitRepo, visitorRepo))
			visitGroup.GET("/:id", handlers.GetVisitHandler(visitRepo))
			visitGroup.POST("/:id/send-credentials", handlers.SendVisitCredentialsHandler(visitRepo))
			visitGroup.PATCH("/:id/extend", handlers.ExtendVisitHandler(visitRepo, auditLogRepo))
		}

		// Profile photo upload
		protected.POST("/users/me/profile-photo", handlers.UploadProfilePhotoHandler(userRepo, cfg))

		// ---------- Scan Events ----------
		protected.POST("/scan", middleware.RequireRole("guard", "admin"), handlers.ProcessScanHandler(scanEventRepo, deviceRepo, userRepo, visitRepo))
		protected.GET("/scan-events", handlers.ListScanEventsHandler(scanEventRepo))
		protected.GET("/scan-events/:id", handlers.GetScanEventHandler(scanEventRepo))
		protected.GET("/guards/me/scans", middleware.RequireRole("guard", "admin"), handlers.GetGuardDailyScansHandler(scanEventRepo, userRepo))

		// ---------- Dashboard (admin only) ----------
		protected.GET("/dashboard/stats", middleware.RequireRole("admin"), handlers.DashboardStatsHandler(deviceRepo, visitRepo, scanEventRepo))
		protected.GET("/dashboard/recent-scans", middleware.RequireRole("admin"), handlers.RecentScansHandler(scanEventRepo))
		protected.GET("/dashboard/daily-log-stats", middleware.RequireRole("admin"), handlers.DailyLogStatsHandler(scanEventRepo))

		// ---------- Audit Logs (admin only) ----------
		protected.GET("/audit-logs", middleware.RequireRole("admin"), handlers.ListAuditLogsHandler(auditLogRepo))
		protected.GET("/audit-logs/:id", middleware.RequireRole("admin"), handlers.GetAuditLogHandler(auditLogRepo))

		// ---------- Schedules ----------
		scheduleGroup := protected.Group("/schedules")
		scheduleGroup.Use(middleware.RequirePermission(types.PermManageSchedules))
		{
			scheduleGroup.GET("", handlers.ListSchedulesHandler(scheduleRepo))
			scheduleGroup.POST("", handlers.CreateScheduleHandler(scheduleRepo, userRepo, gateRepo))
			scheduleGroup.GET("/:id", handlers.GetScheduleHandler(scheduleRepo))
			scheduleGroup.PATCH("/:id", handlers.UpdateScheduleHandler(scheduleRepo))
			scheduleGroup.DELETE("/:id", handlers.DeleteScheduleHandler(scheduleRepo))
		}
		// Guards can see their own schedules
		protected.GET("/guards/me/schedules", middleware.RequireRole("guard"), handlers.GetMySchedulesHandler(scheduleRepo))
	}

	// 7. Start server
	log.Printf("Server starting on port %s", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// HealthCheck godoc
// @Summary Health check
// @Description Returns API and database status
// @Tags Health
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /health [get]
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