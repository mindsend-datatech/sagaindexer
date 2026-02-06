package calculator

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatsCalculator_AddSwap(t *testing.T) {
	calc := NewStatsCalculator()

	calc.AddSwap(big.NewInt(-1000000), big.NewInt(500000))
	calc.AddSwap(big.NewInt(2000000), big.NewInt(-1000000))

	stats := calc.GetStats()

	assert.Equal(t, uint64(2), stats.SwapCount)
	// Volume is absolute value
	assert.Equal(t, "3000000", stats.Volume0.String())
	assert.Equal(t, "1500000", stats.Volume1.String())
}

func TestStatsCalculator_AddMint(t *testing.T) {
	calc := NewStatsCalculator()

	calc.AddMint(big.NewInt(1000000), big.NewInt(500000))
	calc.AddMint(big.NewInt(2000000), big.NewInt(1000000))

	stats := calc.GetStats()

	assert.Equal(t, uint64(2), stats.MintCount)
}

func TestStatsCalculator_AddBurn(t *testing.T) {
	calc := NewStatsCalculator()

	calc.AddBurn(big.NewInt(500000), big.NewInt(250000))

	stats := calc.GetStats()

	assert.Equal(t, uint64(1), stats.BurnCount)
}

func TestStatsCalculator_EstimateFees(t *testing.T) {
	calc := NewStatsCalculator()

	// Set fee tier (0.3% = 3000 basis points)
	calc.SetFeeTier(3000)

	// Add swaps
	calc.AddSwap(big.NewInt(-1000000), big.NewInt(500000))

	stats := calc.GetStats()

	// Fees should be 0.3% of volume
	// Volume0 = 1000000, fees0 = 3000
	// Volume1 = 500000, fees1 = 1500
	assert.Equal(t, "3000", stats.Fees0.String())
	assert.Equal(t, "1500", stats.Fees1.String())
}

func TestStatsCalculator_Clear(t *testing.T) {
	calc := NewStatsCalculator()

	calc.AddSwap(big.NewInt(-1000000), big.NewInt(500000))
	calc.AddMint(big.NewInt(100000), big.NewInt(50000))
	calc.AddBurn(big.NewInt(50000), big.NewInt(25000))

	calc.Clear()

	stats := calc.GetStats()
	assert.Equal(t, uint64(0), stats.SwapCount)
	assert.Equal(t, uint64(0), stats.MintCount)
	assert.Equal(t, uint64(0), stats.BurnCount)
}

func TestStatsCalculator_EmptyStats(t *testing.T) {
	calc := NewStatsCalculator()

	stats := calc.GetStats()

	assert.Equal(t, uint64(0), stats.SwapCount)
	assert.Equal(t, uint64(0), stats.MintCount)
	assert.Equal(t, uint64(0), stats.BurnCount)
	assert.Equal(t, "0", stats.Volume0.String())
	assert.Equal(t, "0", stats.Volume1.String())
}
