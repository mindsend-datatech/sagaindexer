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
	RPCURL         string
	CacheTTL       int // Cache TTL in seconds
	TLSCert        string
	TLSKey         string
	TLSCA          string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		GRPCPort:       getEnv("GRPC_PORT", "50052"),
		TrackerGRPCURL: os.Getenv("TRACKER_GRPC_URL"),
		RedisURL:       os.Getenv("REDIS_URL"),
		RPCURL:         os.Getenv("RPC_URL"),
		CacheTTL:       getEnvInt("CACHE_TTL", 60),
		TLSCert:        os.Getenv("TLS_CERT"),
		TLSKey:         os.Getenv("TLS_KEY"),
		TLSCA:          os.Getenv("TLS_CA"),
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
