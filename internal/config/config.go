package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL           string
	Port                  string
	JWTSecret             string
	AccessTokenExpiryMin  int // minutes, default 15
	RefreshTokenExpiryDay int // days, default 30
	UploadPath            string // directory to store uploaded files, default "./uploads"
	BaseURL               string // public base URL for serving files, default "http://localhost:8080"
}

func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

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

	getEnvStr := func(key string, defaultVal string) string {
		if val := os.Getenv(key); val != "" {
			return val
		}
		return defaultVal
	}

	config := &Config{
		DatabaseURL:           os.Getenv("DATABASE_URL"),
		Port:                  os.Getenv("PORT"),
		JWTSecret:             os.Getenv("JWT_SECRET"),
		AccessTokenExpiryMin:  getEnvInt("ACCESS_TOKEN_EXPIRY_MIN", 15),
		RefreshTokenExpiryDay: getEnvInt("REFRESH_TOKEN_EXPIRY_DAY", 30),
		UploadPath:            getEnvStr("UPLOAD_PATH", "./uploads"),
		BaseURL:               getEnvStr("BASE_URL", "http://localhost:8080"),
	}

	return config, nil
}