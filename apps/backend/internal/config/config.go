package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all runtime configuration for the application.
type Config struct {
	Port       string
	Env        string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// JWTSecret adalah kunci untuk menandatangani token. WAJIB diganti di production.
	JWTSecret string
	// JWTExpiry adalah masa berlaku token, mis. "24h", "1h30m".
	JWTExpiry time.Duration
}

// Load reads configuration from the environment (with an optional .env file).
func Load() (*Config, error) {
	// .env is optional; ignore the error when the file is absent.
	_ = godotenv.Load()

	jwtExpiry, err := getDuration("BE_JWT_EXPIRY", 24*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("BE_JWT_EXPIRY: %w", err)
	}

	return &Config{
		Port:       getEnv("PORT", "8080"),
		Env:        getEnv("APP_ENV", "development"),
		DBHost:     getEnv("BE_DATABASE_HOST", "localhost"),
		DBPort:     getEnv("BE_DATABASE_PORT", "5432"),
		DBUser:     getEnv("BE_DATABASE_USER", "user"),
		DBPassword: getEnv("BE_DATABASE_PASSWORD", "password"),
		DBName:     getEnv("BE_DATABASE_NAME", "mydb"),
		JWTSecret:  getEnv("BE_JWT_SECRET", "dev-secret-change-me"),
		JWTExpiry:  jwtExpiry,
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	return time.ParseDuration(v)
}

// DSN returns the PostgreSQL connection string built from the database fields.
func (c *Config) DSN() string {
	return fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}
