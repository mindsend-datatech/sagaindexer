package calculator

import (
	"math"
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTickToPrice(t *testing.T) {
	tests := []struct {
		name     string
		tick     int32
		expected float64
		delta    float64
	}{
		{
			name:     "tick 0 equals price 1",
			tick:     0,
			expected: 1.0,
			delta:    0.0001,
		},
		{
			name:     "positive tick",
			tick:     1000,
			expected: 1.1052, // 1.0001^1000 ≈ 1.1052
			delta:    0.001,
		},
		{
			name:     "negative tick",
			tick:     -1000,
			expected: 0.9048, // 1.0001^-1000 ≈ 0.9048
			delta:    0.001,
		},
		{
			name:     "large positive tick",
			tick:     100000,
			expected: 22015.46, // 1.0001^100000
			delta:    15.0,
		},
		{
			name:     "large negative tick",
			tick:     -100000,
			expected: 0.0000454, // 1.0001^-100000
			delta:    0.000001,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			price := TickToPrice(tt.tick)
			assert.InDelta(t, tt.expected, price, tt.delta)
		})
	}
}

func TestSqrtPriceX96ToPrice(t *testing.T) {
	// sqrtPriceX96 = sqrt(price) * 2^96
	// For price = 1, sqrtPriceX96 = 2^96
	q96 := new(big.Int).Lsh(big.NewInt(1), 96)

	tests := []struct {
		name         string
		sqrtPriceX96 *big.Int
		expected     float64
		delta        float64
	}{
		{
			name:         "price equals 1",
			sqrtPriceX96: q96,
			expected:     1.0,
			delta:        0.0001,
		},
		{
			name:         "price equals 4 (sqrt=2)",
			sqrtPriceX96: new(big.Int).Mul(q96, big.NewInt(2)),
			expected:     4.0,
			delta:        0.0001,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			price := SqrtPriceX96ToPrice(tt.sqrtPriceX96)
			assert.InDelta(t, tt.expected, price, tt.delta)
		})
	}
}

func TestTWAPCalculator_Calculate(t *testing.T) {
	calc := NewTWAPCalculator()

	// Add data points with block times
	// Simulating swaps at different blocks with different prices
	dataPoints := []DataPoint{
		{BlockNumber: 100, Tick: 0, Timestamp: 1000},      // price = 1.0
		{BlockNumber: 110, Tick: 1000, Timestamp: 1120},   // price ≈ 1.1052
		{BlockNumber: 120, Tick: 2000, Timestamp: 1240},   // price ≈ 1.2214
		{BlockNumber: 130, Tick: 1500, Timestamp: 1360},   // price ≈ 1.1618
	}

	for _, dp := range dataPoints {
		calc.AddDataPoint(dp)
	}

	result, err := calc.Calculate()
	require.NoError(t, err)

	// TWAP = Σ(price_i × duration_i) / Σ(duration_i)
	// Duration 1: 1120-1000 = 120s at price 1.0
	// Duration 2: 1240-1120 = 120s at price 1.1052
	// Duration 3: 1360-1240 = 120s at price 1.2214
	// Note: last point doesn't contribute duration
	// Expected TWAP ≈ (1.0*120 + 1.1052*120 + 1.2214*120) / 360 ≈ 1.1089

	assert.InDelta(t, 1.1089, result.TWAP, 0.01)
	assert.Equal(t, uint32(4), result.DataPoints)
	assert.Equal(t, uint64(100), result.StartBlock)
	assert.Equal(t, uint64(130), result.EndBlock)
}

func TestTWAPCalculator_Calculate_InsufficientData(t *testing.T) {
	calc := NewTWAPCalculator()

	// Only one data point
	calc.AddDataPoint(DataPoint{BlockNumber: 100, Tick: 0, Timestamp: 1000})

	_, err := calc.Calculate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient data")
}

func TestTWAPCalculator_Calculate_Empty(t *testing.T) {
	calc := NewTWAPCalculator()

	_, err := calc.Calculate()
	assert.Error(t, err)
}

func TestTickToSqrtPriceX96(t *testing.T) {
	// Verify tick 0 gives sqrtPrice = 2^96
	sqrtPrice := TickToSqrtPriceX96(0)
	q96 := new(big.Int).Lsh(big.NewInt(1), 96)

	// Allow some precision loss
	diff := new(big.Int).Sub(sqrtPrice, q96)
	diffFloat := new(big.Float).SetInt(diff)
	q96Float := new(big.Float).SetInt(q96)
	ratio, _ := new(big.Float).Quo(diffFloat, q96Float).Float64()

	assert.True(t, math.Abs(ratio) < 0.0001, "tick 0 should give sqrtPriceX96 close to 2^96")
}
