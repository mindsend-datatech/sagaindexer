package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Success(t *testing.T) {
	os.Setenv("TRACKER_GRPC_URL", "tracker:50051")
	os.Setenv("GRPC_PORT", "50052")
	os.Setenv("REDIS_URL", "redis:6379")
	defer func() {
		os.Unsetenv("TRACKER_GRPC_URL")
		os.Unsetenv("GRPC_PORT")
		os.Unsetenv("REDIS_URL")
	}()

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "tracker:50051", cfg.TrackerGRPCURL)
	assert.Equal(t, "50052", cfg.GRPCPort)
	assert.Equal(t, "redis:6379", cfg.RedisURL)
}

func TestLoad_MissingTrackerURL(t *testing.T) {
	os.Unsetenv("TRACKER_GRPC_URL")

	_, err := Load()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "TRACKER_GRPC_URL")
}

func TestLoad_DefaultPort(t *testing.T) {
	os.Setenv("TRACKER_GRPC_URL", "tracker:50051")
	os.Unsetenv("GRPC_PORT")
	defer os.Unsetenv("TRACKER_GRPC_URL")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "50052", cfg.GRPCPort)
}

func TestLoad_DefaultCacheTTL(t *testing.T) {
	os.Setenv("TRACKER_GRPC_URL", "tracker:50051")
	os.Unsetenv("CACHE_TTL")
	defer os.Unsetenv("TRACKER_GRPC_URL")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, 60, cfg.CacheTTL)
}

func TestLoad_CustomCacheTTL(t *testing.T) {
	os.Setenv("TRACKER_GRPC_URL", "tracker:50051")
	os.Setenv("CACHE_TTL", "120")
	defer func() {
		os.Unsetenv("TRACKER_GRPC_URL")
		os.Unsetenv("CACHE_TTL")
	}()

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, 120, cfg.CacheTTL)
}
