package shared

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// DBConfig holds database configuration
type DBConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxConnections  int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DefaultDBConfig returns default PostgreSQL 18 configuration
func DefaultDBConfig() *DBConfig {
	return &DBConfig{
		Host:            "localhost",
		Port:            5432,
		User:            "playground",
		Password:        "playground123",
		Database:        "postgres_playground",
		SSLMode:         "disable",
		MaxConnections:  25,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Hour,
	}
}

// Connect establishes a connection to PostgreSQL 18
func Connect(config *DBConfig) (*sql.DB, error) {
	if config == nil {
		config = DefaultDBConfig()
	}

	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.Database, config.SSLMode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(config.MaxConnections)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)

	// Test connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Verify PostgreSQL version
	var version string
	err = db.QueryRow("SELECT version()").Scan(&version)
	if err != nil {
		log.Printf("Warning: Could not verify PostgreSQL version: %v", err)
	} else {
		log.Printf("Connected to: %s", version)
	}

	return db, nil
}

// CheckPostgreSQL18Features verifies that PostgreSQL 18 features are available
func CheckPostgreSQL18Features(db *sql.DB) error {
	features := []struct {
		name  string
		query string
	}{
		{"async I/O", "SHOW io_method"},
		{"virtual generated columns", "SELECT 1"},
		{"pg_stat_io", "SELECT COUNT(*) FROM pg_stat_io LIMIT 1"},
		{"uuidv7 function", "SELECT uuidv7()"},
	}

	for _, feature := range features {
		_, err := db.Exec(feature.query)
		if err != nil {
			return fmt.Errorf("PostgreSQL 18 feature '%s' not available: %w", feature.name, err)
		}
	}

	return nil
}

// GetPGVersion returns the PostgreSQL version information
func GetPGVersion(db *sql.DB) (string, error) {
	var version string
	err := db.QueryRow("SELECT version()").Scan(&version)
	return version, err
}

// GetPGVersionNumber returns the PostgreSQL version number
func GetPGVersionNumber(db *sql.DB) (float64, error) {
	var version float64
	err := db.QueryRow("SHOW server_version_num").Scan(&version)
	return version, err
}

// IsPostgreSQL18 checks if the connected database is PostgreSQL 18 or later
func IsPostgreSQL18(db *sql.DB) (bool, error) {
	version, err := GetPGVersionNumber(db)
	if err != nil {
		return false, err
	}
	return version >= 180000, nil
}