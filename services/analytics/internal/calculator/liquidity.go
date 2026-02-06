package calculator

import (
	"fmt"
	"math/big"
	"sort"
)

// Position represents a liquidity position in a tick range.
type Position struct {
	TickLower int32
	TickUpper int32
	Liquidity *big.Int
}

// TickLiquidityInfo represents liquidity at a specific tick range.
type TickLiquidityInfo struct {
	TickLower  int32
	TickUpper  int32
	Liquidity  string
	PriceLower string
	PriceUpper string
}

// LiquidityDistribution represents the liquidity distribution result.
type LiquidityDistribution struct {
	CurrentTick    int32
	CurrentPrice   string
	TotalLiquidity string
	Ticks          []TickLiquidityInfo
	BlockNumber    uint64
}

// LiquidityCalculator computes liquidity distribution from mint/burn events.
type LiquidityCalculator struct {
	positions []Position
}

// NewLiquidityCalculator creates a new liquidity calculator.
func NewLiquidityCalculator() *LiquidityCalculator {
	return &LiquidityCalculator{
		positions: make([]Position, 0),
	}
}

// AddPosition adds liquidity to a tick range (from mint events).
func (c *LiquidityCalculator) AddPosition(tickLower, tickUpper int32, liquidity *big.Int) {
	c.positions = append(c.positions, Position{
		TickLower: tickLower,
		TickUpper: tickUpper,
		Liquidity: new(big.Int).Set(liquidity),
	})
}

// RemovePosition removes liquidity from a tick range (from burn events).
func (c *LiquidityCalculator) RemovePosition(tickLower, tickUpper int32, liquidity *big.Int) {
	// Add as negative liquidity
	c.positions = append(c.positions, Position{
		TickLower: tickLower,
		TickUpper: tickUpper,
		Liquidity: new(big.Int).Neg(liquidity),
	})
}

// GetActiveLiquidity returns the total liquidity at a specific tick.
func (c *LiquidityCalculator) GetActiveLiquidity(currentTick int32) *big.Int {
	total := big.NewInt(0)

	for _, pos := range c.positions {
		if tickInRange(currentTick, pos.TickLower, pos.TickUpper) {
			total.Add(total, pos.Liquidity)
		}
	}

	// Ensure non-negative
	if total.Sign() < 0 {
		return big.NewInt(0)
	}
	return total
}

// GetDistribution returns liquidity distribution around the current tick.
func (c *LiquidityCalculator) GetDistribution(currentTick int32, numRanges int) *LiquidityDistribution {
	if numRanges <= 0 {
		numRanges = 20 // Default number of ranges
	}

	// Default tick spacing for most pools
	tickSpacing := int32(60)

	// Calculate range bounds
	halfRanges := numRanges / 2
	minTick := currentTick - int32(halfRanges)*tickSpacing
	maxTick := currentTick + int32(halfRanges)*tickSpacing

	// Aggregate liquidity by tick ranges
	tickLiquidity := make(map[int32]*big.Int)

	for _, pos := range c.positions {
		// Align to tick spacing
		alignedLower := (pos.TickLower / tickSpacing) * tickSpacing
		alignedUpper := (pos.TickUpper / tickSpacing) * tickSpacing

		// Distribute liquidity across tick ranges
		for tick := alignedLower; tick < alignedUpper; tick += tickSpacing {
			if tick < minTick || tick >= maxTick {
				continue
			}

			if tickLiquidity[tick] == nil {
				tickLiquidity[tick] = big.NewInt(0)
			}
			tickLiquidity[tick].Add(tickLiquidity[tick], pos.Liquidity)
		}
	}

	// Convert to sorted slice
	ticks := make([]TickLiquidityInfo, 0, len(tickLiquidity))
	totalLiquidity := big.NewInt(0)

	for tick, liq := range tickLiquidity {
		if liq.Sign() <= 0 {
			continue
		}

		totalLiquidity.Add(totalLiquidity, liq)

		ticks = append(ticks, TickLiquidityInfo{
			TickLower:  tick,
			TickUpper:  tick + tickSpacing,
			Liquidity:  liq.String(),
			PriceLower: fmt.Sprintf("%.6f", TickToPrice(tick)),
			PriceUpper: fmt.Sprintf("%.6f", TickToPrice(tick+tickSpacing)),
		})
	}

	// Sort by tick
	sort.Slice(ticks, func(i, j int) bool {
		return ticks[i].TickLower < ticks[j].TickLower
	})

	return &LiquidityDistribution{
		CurrentTick:    currentTick,
		CurrentPrice:   fmt.Sprintf("%.6f", TickToPrice(currentTick)),
		TotalLiquidity: totalLiquidity.String(),
		Ticks:          ticks,
	}
}

// Clear resets the calculator.
func (c *LiquidityCalculator) Clear() {
	c.positions = c.positions[:0]
}

// tickInRange checks if a tick is within a position's range.
// In Uniswap V3, the range is [tickLower, tickUpper)
func tickInRange(tick, tickLower, tickUpper int32) bool {
	return tick >= tickLower && tick < tickUpper
}
