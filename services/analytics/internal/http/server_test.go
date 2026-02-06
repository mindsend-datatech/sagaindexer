package http

import (
	"net/http/httptest"
	"testing"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"
	analyticsgrpc "sagaindexer/services/analytics/internal/grpc"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestApp() *fiber.App {
	grpcServer := analyticsgrpc.NewServer(nil) // nil tracker client
	httpServer := NewServer(grpcServer)

	app := fiber.New()
	httpServer.RegisterRoutes(app)
	return app
}

func TestServer_GetTWAP_InvalidPool(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/pools/invalid/twap", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	// Should return error because pool is invalid
	assert.Equal(t, 500, resp.StatusCode)
}

func TestServer_GetLiquidityDistribution_InvalidPool(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/pools/invalid/liquidity", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, 500, resp.StatusCode)
}

func TestServer_GetPoolStats_InvalidPool(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/v1/pools/invalid/stats", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, 500, resp.StatusCode)
}

func TestParseTimeRange(t *testing.T) {
	tests := []struct {
		input    string
		expected analyticsv1.TimeRange
	}{
		{"1h", analyticsv1.TimeRange_TIME_RANGE_1H},
		{"24h", analyticsv1.TimeRange_TIME_RANGE_24H},
		{"7d", analyticsv1.TimeRange_TIME_RANGE_7D},
		{"30d", analyticsv1.TimeRange_TIME_RANGE_30D},
		{"invalid", analyticsv1.TimeRange_TIME_RANGE_1H}, // Default
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := parseTimeRange(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
