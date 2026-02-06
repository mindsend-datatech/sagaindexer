package calculator

import (
	"math/big"
)

// PoolStats contains aggregated pool statistics.
type PoolStats struct {
	SwapCount uint64
	MintCount uint64
	BurnCount uint64
	Volume0   *big.Int
	Volume1   *big.Int
	Fees0     *big.Int
	Fees1     *big.Int
	FromBlock uint64
	ToBlock   uint64
}

// StatsCalculator aggregates pool statistics from events.
type StatsCalculator struct {
	swapCount uint64
	mintCount uint64
	burnCount uint64
	volume0   *big.Int
	volume1   *big.Int
	feeTier   int64 // In basis points (e.g., 3000 = 0.3%)
}

// NewStatsCalculator creates a new stats calculator.
func NewStatsCalculator() *StatsCalculator {
	return &StatsCalculator{
		volume0: big.NewInt(0),
		volume1: big.NewInt(0),
		feeTier: 3000, // Default 0.3% fee tier
	}
}

// SetFeeTier sets the fee tier in basis points.
func (c *StatsCalculator) SetFeeTier(feeTier int64) {
	c.feeTier = feeTier
}

// AddSwap records a swap event.
func (c *StatsCalculator) AddSwap(amount0, amount1 *big.Int) {
	c.swapCount++

	// Volume is absolute value of amounts
	absAmount0 := new(big.Int).Abs(amount0)
	absAmount1 := new(big.Int).Abs(amount1)

	c.volume0.Add(c.volume0, absAmount0)
	c.volume1.Add(c.volume1, absAmount1)
}

// AddMint records a mint event.
func (c *StatsCalculator) AddMint(amount0, amount1 *big.Int) {
	c.mintCount++
}

// AddBurn records a burn event.
func (c *StatsCalculator) AddBurn(amount0, amount1 *big.Int) {
	c.burnCount++
}

// GetStats returns the aggregated statistics.
func (c *StatsCalculator) GetStats() *PoolStats {
	// Calculate fees: volume * feeTier / 1_000_000 (basis points)
	fees0 := new(big.Int).Mul(c.volume0, big.NewInt(c.feeTier))
	fees0.Div(fees0, big.NewInt(1_000_000))

	fees1 := new(big.Int).Mul(c.volume1, big.NewInt(c.feeTier))
	fees1.Div(fees1, big.NewInt(1_000_000))

	return &PoolStats{
		SwapCount: c.swapCount,
		MintCount: c.mintCount,
		BurnCount: c.burnCount,
		Volume0:   new(big.Int).Set(c.volume0),
		Volume1:   new(big.Int).Set(c.volume1),
		Fees0:     fees0,
		Fees1:     fees1,
	}
}

// Clear resets the calculator.
func (c *StatsCalculator) Clear() {
	c.swapCount = 0
	c.mintCount = 0
	c.burnCount = 0
	c.volume0 = big.NewInt(0)
	c.volume1 = big.NewInt(0)
}
