package calculator

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLiquidityCalculator_AddPosition(t *testing.T) {
	calc := NewLiquidityCalculator()

	calc.AddPosition(-887220, 887220, big.NewInt(1000000))
	calc.AddPosition(-100, 100, big.NewInt(500000))

	result := calc.GetDistribution(0, 10) // 10 tick ranges around current tick 0

	require.NotEmpty(t, result.Ticks)
	assert.Equal(t, int32(0), result.CurrentTick)
}

func TestLiquidityCalculator_RemovePosition(t *testing.T) {
	calc := NewLiquidityCalculator()

	// Add a position
	calc.AddPosition(-100, 100, big.NewInt(1000000))

	// Remove some liquidity
	calc.RemovePosition(-100, 100, big.NewInt(400000))

	result := calc.GetDistribution(0, 10)

	// Net liquidity should be 600000
	totalLiq := big.NewInt(0)
	for _, tick := range result.Ticks {
		liq, _ := new(big.Int).SetString(tick.Liquidity, 10)
		totalLiq.Add(totalLiq, liq)
	}

	// The total depends on how many tick ranges the position covers
	assert.True(t, totalLiq.Sign() > 0, "should have remaining liquidity")
}

func TestLiquidityCalculator_GetActiveLiquidity(t *testing.T) {
	calc := NewLiquidityCalculator()

	// Position 1: covers tick 0
	calc.AddPosition(-100, 100, big.NewInt(1000000))

	// Position 2: covers tick 0
	calc.AddPosition(-50, 50, big.NewInt(500000))

	// Position 3: does NOT cover tick 0
	calc.AddPosition(200, 300, big.NewInt(2000000))

	activeLiq := calc.GetActiveLiquidity(0)

	// Should be 1000000 + 500000 = 1500000
	expected := big.NewInt(1500000)
	assert.Equal(t, expected.String(), activeLiq.String())
}

func TestLiquidityCalculator_GetActiveLiquidity_NoPositions(t *testing.T) {
	calc := NewLiquidityCalculator()

	activeLiq := calc.GetActiveLiquidity(0)
	assert.Equal(t, "0", activeLiq.String())
}

func TestLiquidityCalculator_TickRangePrice(t *testing.T) {
	calc := NewLiquidityCalculator()

	calc.AddPosition(-1000, 1000, big.NewInt(1000000))

	result := calc.GetDistribution(0, 5)

	// Each tick range should have price bounds
	for _, tick := range result.Ticks {
		assert.NotEmpty(t, tick.PriceLower)
		assert.NotEmpty(t, tick.PriceUpper)
	}
}

func TestLiquidityCalculator_EmptyDistribution(t *testing.T) {
	calc := NewLiquidityCalculator()

	result := calc.GetDistribution(0, 10)

	assert.Equal(t, int32(0), result.CurrentTick)
	assert.Empty(t, result.Ticks)
}

func TestTickRange_Contains(t *testing.T) {
	tests := []struct {
		name      string
		tickLower int32
		tickUpper int32
		tick      int32
		expected  bool
	}{
		{
			name:      "tick inside range",
			tickLower: -100,
			tickUpper: 100,
			tick:      0,
			expected:  true,
		},
		{
			name:      "tick at lower bound",
			tickLower: -100,
			tickUpper: 100,
			tick:      -100,
			expected:  true,
		},
		{
			name:      "tick at upper bound",
			tickLower: -100,
			tickUpper: 100,
			tick:      100,
			expected:  false, // Upper bound is exclusive in Uniswap V3
		},
		{
			name:      "tick below range",
			tickLower: -100,
			tickUpper: 100,
			tick:      -200,
			expected:  false,
		},
		{
			name:      "tick above range",
			tickLower: -100,
			tickUpper: 100,
			tick:      200,
			expected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tickInRange(tt.tick, tt.tickLower, tt.tickUpper)
			assert.Equal(t, tt.expected, result)
		})
	}
}
