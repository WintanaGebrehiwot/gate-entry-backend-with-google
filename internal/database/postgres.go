package database

import (
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Config holds database connection parameters.
type Config struct {
	DSN             string        // PostgreSQL connection string
	MaxOpenConns    int           // Maximum number of open connections
	MaxIdleConns    int           // Maximum number of idle connections
	ConnMaxLifetime time.Duration // Maximum amount of time a connection may be reused
	ConnMaxIdleTime time.Duration // Maximum amount of time a connection may be idle
	LogLevel        logger.LogLevel
}

// DefaultConfig returns a sensible default configuration.
func DefaultConfig(dsn string) Config {
	return Config{
		DSN:             dsn,
		MaxOpenConns:    25,
		MaxIdleConns:    10,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 1 * time.Minute,
		LogLevel:        logger.Warn,
	}
}

// Connect initializes a GORM database connection with the given configuration.
func Connect(cfg Config) (*gorm.DB, error) {
	// Open a GORM connection
	db, err := gorm.Open(postgres.Open(cfg.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(cfg.LogLevel),
		// Uncomment to skip default transaction for a slight performance gain
		// SkipDefaultTransaction: true,
		// PrepareStmt:            true,
	})
	if err != nil {
		log.Printf("Failed to connect to database: %v", err)
		return nil, err
	}

	// Get the underlying *sql.DB to configure the connection pool
	sqlDB, err := db.DB()
	if err != nil {
		log.Printf("Failed to get underlying sql.DB: %v", err)
		return nil, err
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	// Verify the connection
	if err = sqlDB.Ping(); err != nil {
		log.Printf("Database ping failed: %v", err)
		return nil, err
	}

	log.Println("Successfully connected to PostgreSQL database with GORM")
	return db, nil
}

// AutoMigrate runs automatic migrations for all models.
// Use only in development or with caution in production.
func AutoMigrate(db *gorm.DB, models ...interface{}) error {
	return db.AutoMigrate(models...)
}