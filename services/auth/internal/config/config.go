package config

import (
	"fmt"
	"os"
	"time"
)

// Config holds auth service configuration.
type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	TokenDuration   time.Duration
	SessionDuration time.Duration
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	dbURL := os.Getenv("DATABASE_URL")
	// For now, allow empty DB URL (using in-memory store)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET environment variable is required")
	}

	if len(jwtSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	return &Config{
		Port:            port,
		DatabaseURL:     dbURL,
		JWTSecret:       jwtSecret,
		TokenDuration:   15 * time.Minute,
		SessionDuration: 7 * 24 * time.Hour, // 7 days
	}, nil
}
