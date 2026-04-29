package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL            string
	Port                   string
	JWTSecret              string
	AccessTokenExpiryMin   int // in minutes, default 15
	RefreshTokenExpiryDay  int // in days, default 30
}

func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// Helper to read int env vars with a default
	getEnvInt := func(key string, defaultVal int) int {
		valStr := os.Getenv(key)
		if valStr == "" {
			return defaultVal
		}
		val, err := strconv.Atoi(valStr)
		if err != nil {
			log.Printf("Warning: invalid integer for %s, using default %d", key, defaultVal)
			return defaultVal
		}
		return val
	}

	config := &Config{
		DatabaseURL:           os.Getenv("DATABASE_URL"),
		Port:                  os.Getenv("PORT"),
		JWTSecret:             os.Getenv("JWT_SECRET"),
		AccessTokenExpiryMin:  getEnvInt("ACCESS_TOKEN_EXPIRY_MIN", 15),
		RefreshTokenExpiryDay: getEnvInt("REFRESH_TOKEN_EXPIRY_DAY", 30),
	}

	return config, nil
}