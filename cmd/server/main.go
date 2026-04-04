package main

import (
	"os"
	"net/http"

	"github.com/gin-gonic/gin"

	"gate-entry-backend/internal/database"

	appauth "gate-entry-backend/internal/auth"

	"go.uber.org/zap"
	"github.com/joho/godotenv"
	"net"
	"sync"

	"gate-entry-backend/proto"
	"google.golang.org/grpc"
)

var logger *zap.Logger

func initLogger() {
	var err error
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "production" {
		logger, err = zap.NewProduction()
	} else {
		logger, err = zap.NewDevelopment()
	}
	if err != nil {
		panic(err)
	}
}

func main() {
	// Load environment variables
	godotenv.Load()

	// Initialize logger
	initLogger()
	defer logger.Sync()

	logger.Info("Starting gate-entry-backend server")

	authApp := appauth.New()
	logger.Info("GoBetterAuth initialized")

	// Initialize database
	db, err := database.InitDB()
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	logger.Info("Database connected successfully")
	_ = db // Use db in your handlers

	// Get host from environment
	host := os.Getenv("HOST")
	if host == "" {
		host = "0.0.0.0"
	}
	// Get HTTP port from environment
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := host + ":" + port

	// Start gRPC and HTTP servers concurrently
	var wg sync.WaitGroup
	wg.Add(2)

	// Start gRPC server
	go func() {
		defer wg.Done()
		grpcPort := os.Getenv("GRPC_PORT")
		if grpcPort == "" {
			grpcPort = "50051"
		}
		grpcAddr := host + ":" + grpcPort
		logger.Info("Starting gRPC server", zap.String("address", grpcAddr))

		lis, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			logger.Fatal("Failed to listen for gRPC", zap.Error(err))
		}

		grpcServer := grpc.NewServer()
		proto.RegisterGreeterServer(grpcServer, &proto.GreeterService{})
		if err := grpcServer.Serve(lis); err != nil {
			logger.Fatal("Failed to serve gRPC", zap.Error(err))
		}
	}()

	// Start HTTP server
	go func() {
		defer wg.Done()
	logger.Info("Starting HTTP server", zap.String("address", addr))

	// Create Gin router
	r := gin.Default()

	r.Any("/api/auth", gin.WrapH(authApp.Handler()))
	r.Any("/api/auth/*authPath", gin.WrapH(authApp.Handler()))

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Server is running",
		})
	})

	// Root endpoint
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to gate-entry-backend!",
		})
	})

	// Start server
	if err := r.Run(addr); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
	}()

	wg.Wait()
}
