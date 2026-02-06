package grpc

import (
	"context"
	"testing"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServer_GetPoolStats_InvalidPool(t *testing.T) {
	server := NewServer(nil) // nil tracker client for unit test
	ctx := context.Background()

	req := &analyticsv1.PoolStatsRequest{
		PoolAddress: "invalid",
		TimeRange:   analyticsv1.TimeRange_TIME_RANGE_1H,
	}

	_, err := server.GetPoolStats(ctx, req)
	assert.Error(t, err)
}

func TestServer_GetTWAP_InvalidPool(t *testing.T) {
	server := NewServer(nil)
	ctx := context.Background()

	req := &analyticsv1.TWAPRequest{
		PoolAddress: "invalid",
		TimeRange:   analyticsv1.TimeRange_TIME_RANGE_1H,
	}

	_, err := server.GetTWAP(ctx, req)
	assert.Error(t, err)
}

func TestServer_GetLiquidityDistribution_InvalidPool(t *testing.T) {
	server := NewServer(nil)
	ctx := context.Background()

	req := &analyticsv1.LiquidityDistributionRequest{
		PoolAddress: "invalid",
	}

	_, err := server.GetLiquidityDistribution(ctx, req)
	assert.Error(t, err)
}

func TestTimeRangeToBlocks(t *testing.T) {
	tests := []struct {
		name        string
		timeRange   analyticsv1.TimeRange
		expected    uint64
		description string
	}{
		{
			name:        "1 hour",
			timeRange:   analyticsv1.TimeRange_TIME_RANGE_1H,
			expected:    300, // ~12s per block, 3600s / 12 = 300 blocks
			description: "1 hour = ~300 blocks",
		},
		{
			name:        "24 hours",
			timeRange:   analyticsv1.TimeRange_TIME_RANGE_24H,
			expected:    7200, // 24 * 300 = 7200 blocks
			description: "24 hours = ~7200 blocks",
		},
		{
			name:        "7 days",
			timeRange:   analyticsv1.TimeRange_TIME_RANGE_7D,
			expected:    50400, // 7 * 7200 = 50400 blocks
			description: "7 days = ~50400 blocks",
		},
		{
			name:        "30 days",
			timeRange:   analyticsv1.TimeRange_TIME_RANGE_30D,
			expected:    216000, // 30 * 7200 = 216000 blocks
			description: "30 days = ~216000 blocks",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks := timeRangeToBlocks(tt.timeRange)
			assert.Equal(t, tt.expected, blocks)
		})
	}
}

func TestServer_ValidPoolAddress(t *testing.T) {
	server := NewServer(nil)
	ctx := context.Background()

	// Valid pool address format but no tracker client
	req := &analyticsv1.PoolStatsRequest{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		TimeRange:   analyticsv1.TimeRange_TIME_RANGE_1H,
	}

	// Should fail because tracker client is nil, not because of validation
	_, err := server.GetPoolStats(ctx, req)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "tracker client not configured")
}
