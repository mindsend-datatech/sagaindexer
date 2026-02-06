package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds analytics service configuration.
type Config struct {
	GRPCPort       string
	TrackerGRPCURL string
	RedisURL       string
	CacheTTL       int // Cache TTL in seconds
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		GRPCPort:       getEnv("GRPC_PORT", "50052"),
		TrackerGRPCURL: os.Getenv("TRACKER_GRPC_URL"),
		RedisURL:       os.Getenv("REDIS_URL"),
		CacheTTL:       getEnvInt("CACHE_TTL", 60),
	}

	if cfg.TrackerGRPCURL == "" {
		return nil, fmt.Errorf("TRACKER_GRPC_URL is required")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}
