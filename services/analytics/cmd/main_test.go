package main

import (
	"os"
	"testing"

	"sagaindexer/services/analytics/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetupServer_Success(t *testing.T) {
	// Skip if no tracker available
	t.Skip("requires running tracker service")
}

func TestConfig_Load(t *testing.T) {
	os.Setenv("TRACKER_GRPC_URL", "localhost:50051")
	defer os.Unsetenv("TRACKER_GRPC_URL")

	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, "localhost:50051", cfg.TrackerGRPCURL)
	assert.Equal(t, "50052", cfg.GRPCPort)
}

func TestConfig_MissingTrackerURL(t *testing.T) {
	os.Unsetenv("TRACKER_GRPC_URL")

	_, err := config.Load()
	assert.Error(t, err)
}
