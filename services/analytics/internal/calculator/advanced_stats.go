package calculator

import (
	"math"
)

// AdvancedStats contains complex DeFi metrics.
type AdvancedStats struct {
	ImpermanentLoss    float64
	Volatility         float64
	ArbitrageIntensity float64
	CapitalEfficiency  float64
}

// AdvancedStatsCalculator computes complex metrics from price history and liquidity.
type AdvancedStatsCalculator struct {
	dataPoints []DataPoint
}

// NewAdvancedStatsCalculator creates a new advanced stats calculator.
func NewAdvancedStatsCalculator(dataPoints []DataPoint) *AdvancedStatsCalculator {
	return &AdvancedStatsCalculator{
		dataPoints: dataPoints,
	}
}

// Calculate computes all advanced metrics.
func (c *AdvancedStatsCalculator) Calculate(volumeTotal float64, liquidity float64) *AdvancedStats {
	if len(c.dataPoints) < 2 {
		return &AdvancedStats{}
	}

	return &AdvancedStats{
		ImpermanentLoss:    c.calculateIL(),
		Volatility:         c.calculateVolatility(),
		ArbitrageIntensity: c.calculateArbitrageIntensity(),
		CapitalEfficiency:  c.calculateEfficiency(volumeTotal, liquidity),
	}
}

// calculateIL computes Impermanent Loss between first and last data point.
// IL = (2 * sqrt(P1/P0)) / (1 + P1/P0) - 1
func (c *AdvancedStatsCalculator) calculateIL() float64 {
	p0 := TickToPrice(c.dataPoints[0].Tick)
	p1 := TickToPrice(c.dataPoints[len(c.dataPoints)-1].Tick)

	if p0 == 0 {
		return 0
	}

	priceRatio := p1 / p0
	il := (2 * math.Sqrt(priceRatio)) / (1 + priceRatio) - 1
	return il
}

// calculateVolatility computes the annualized volatility of the price returns.
func (c *AdvancedStatsCalculator) calculateVolatility() float64 {
	if len(c.dataPoints) < 2 {
		return 0
	}

	var sumReturns float64
	returns := make([]float64, 0, len(c.dataPoints)-1)

	for i := 1; i < len(c.dataPoints); i++ {
		pPrev := TickToPrice(c.dataPoints[i-1].Tick)
		pCurr := TickToPrice(c.dataPoints[i].Tick)

		if pPrev > 0 && pCurr > 0 {
			ret := math.Log(pCurr / pPrev)
			returns = append(returns, ret)
			sumReturns += ret
		}
	}

	if len(returns) == 0 {
		return 0
	}

	mean := sumReturns / float64(len(returns))
	var sumSqDiff float64
	for _, r := range returns {
		sumSqDiff += math.Pow(r-mean, 2)
	}

	variance := sumSqDiff / float64(len(returns))
	return math.Sqrt(variance) // Return raw standard deviation for simplicity in thesis
}

// calculateArbitrageIntensity measures price deviations from a local moving average.
func (c *AdvancedStatsCalculator) calculateArbitrageIntensity() float64 {
	if len(c.dataPoints) < 5 { // Need some points for a "norm"
		return 0
	}

	// Calculate a moving average and see how often prices "jump" significantly
	// High intensity means the pool price stays away from the average for some time
	var intensity float64
	var deviations float64

	// Simple proxy: % of points that deviate > 0.5% from the previous point
	for i := 1; i < len(c.dataPoints); i++ {
		pPrev := TickToPrice(c.dataPoints[i-1].Tick)
		pCurr := TickToPrice(c.dataPoints[i].Tick)

		if pPrev > 0 {
			diff := math.Abs(pCurr-pPrev) / pPrev
			if diff > 0.005 { // 0.5% jump
				deviations++
			}
		}
	}

	intensity = deviations / float64(len(c.dataPoints))
	return intensity
}

// calculateEfficiency computes the ratio of volume generated per unit of liquidity.
func (c *AdvancedStatsCalculator) calculateEfficiency(volumeTotal float64, liquidity float64) float64 {
	if liquidity == 0 {
		return 0
	}
	return volumeTotal / liquidity
}
