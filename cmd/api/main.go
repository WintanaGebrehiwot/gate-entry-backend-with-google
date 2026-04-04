package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	// Using the module name from your go.mod
	"gate_entry/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		dsn = "host=db user=admin password=gate_password_123 dbname=gate_entry_db port=5432 sslmode=disable"
	}

	var db *gorm.DB
	var err error

	// Retry logic for Docker Compose startup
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

	// Automated table creation based on core functional requirements [cite: 16]
	log.Println("Syncing database schema...")
	db.AutoMigrate(&models.User{}, &models.Device{}, &models.Guard{}, &models.MovementLog{})

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Gate Entry System Backend: Operational")
	})

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
