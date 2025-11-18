package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	// Database
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string

	// Server
	ServerPort string

	// JWT
	JWTSecret        string
	JWTAccessExpiry  time.Duration
	JWTRefreshExpiry time.Duration
}

func Load() *Config {
	// Try to load .env file from project root (two levels up from backend/)
	// In Docker, environment variables are passed directly, so this will fail gracefully
	_ = godotenv.Load("../.env")

	// Parse JWT expiry durations
	accessExpiry, err := time.ParseDuration(getEnv("JWT_ACCESS_EXPIRY", "15m"))
	if err != nil {
		log.Fatalf("Invalid JWT_ACCESS_EXPIRY: %v", err)
	}

	refreshExpiry, err := time.ParseDuration(getEnv("JWT_REFRESH_EXPIRY", "168h"))
	if err != nil {
		log.Fatalf("Invalid JWT_REFRESH_EXPIRY: %v", err)
	}

	return &Config{
		DBHost:           getEnv("POSTGRES_HOST", "localhost"),
		DBPort:           getEnv("POSTGRES_PORT", "5433"),
		DBName:           getEnv("POSTGRES_DB", "authdb"),
		DBUser:           getEnv("POSTGRES_USER", "authuser"),
		DBPassword:       getEnv("POSTGRES_PASSWORD", ""),
		ServerPort:       getEnv("BACKEND_PORT", "8080"),
		JWTSecret:        getEnv("JWT_SECRET", ""),
		JWTAccessExpiry:  accessExpiry,
		JWTRefreshExpiry: refreshExpiry,
	}
}

func (c *Config) DatabaseURL() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
