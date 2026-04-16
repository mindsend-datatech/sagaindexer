package config

import (
	"os"
)

// Config holds saga orchestrator configuration.
type Config struct {
	TrackerGRPCURL   string
	AnalyticsGRPCURL string
	TLSCert          string
	TLSKey           string
	TLSCA            string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	return &Config{
		TrackerGRPCURL:   getEnv("TRACKER_GRPC_URL", "localhost:50051"),
		AnalyticsGRPCURL: getEnv("ANALYTICS_GRPC_URL", "localhost:50052"),
		TLSCert:          os.Getenv("TLS_CERT"),
		TLSKey:           os.Getenv("TLS_KEY"),
		TLSCA:            os.Getenv("TLS_CA"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
