package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http" // <-- Added this import
	"os"
	"time"

	_ "github.com/lib/pq" // Postgres driver
)

func main() {
	// 1. Get configuration from Environment Variables
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	// Create the connection string (DSN)
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var db *sql.DB
	var err error

	// 2. Retry logic: Wait for the database to be ready
	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", psqlInfo)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		log.Printf("Database not ready yet... (attempt %d/10): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("Could not connect to database after 10 attempts")
	}

	defer db.Close()
	log.Println("Successfully connected to the gate_entry database!")

	// 3. Simple HTTP Server
	// This creates a simple health-check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Gate Entry API is connected to the database and running!")
	})

	log.Println("Gate Entry API is running on port 8080...")

	// Start the server (This blocks forever legitimately, waiting for requests)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server crashed: ", err)
	}
}
