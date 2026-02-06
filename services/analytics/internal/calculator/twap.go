package calculator

import (
	"errors"
	"math"
	"math/big"
	"sort"
)

// DataPoint represents a price observation at a specific block.
type DataPoint struct {
	BlockNumber uint64
	Tick        int32
	Timestamp   int64
	SqrtPriceX96 *big.Int
}

// TWAPResult contains the calculated TWAP and metadata.
type TWAPResult struct {
	TWAP        float64
	TWAPInverse float64
	StartBlock  uint64
	EndBlock    uint64
	StartTime   int64
	EndTime     int64
	DataPoints  uint32
}

// TWAPCalculator computes Time-Weighted Average Price from swap events.
type TWAPCalculator struct {
	dataPoints []DataPoint
}

// NewTWAPCalculator creates a new TWAP calculator.
func NewTWAPCalculator() *TWAPCalculator {
	return &TWAPCalculator{
		dataPoints: make([]DataPoint, 0),
	}
}

// AddDataPoint adds a price observation.
func (c *TWAPCalculator) AddDataPoint(dp DataPoint) {
	c.dataPoints = append(c.dataPoints, dp)
}

// Calculate computes the Time-Weighted Average Price.
// TWAP = Σ(price_i × duration_i) / Σ(duration_i)
func (c *TWAPCalculator) Calculate() (*TWAPResult, error) {
	if len(c.dataPoints) == 0 {
		return nil, errors.New("no data points")
	}

	if len(c.dataPoints) < 2 {
		return nil, errors.New("insufficient data points: need at least 2")
	}

	// Sort by timestamp
	sort.Slice(c.dataPoints, func(i, j int) bool {
		return c.dataPoints[i].Timestamp < c.dataPoints[j].Timestamp
	})

	var weightedSum float64
	var totalDuration int64

	for i := 0; i < len(c.dataPoints)-1; i++ {
		current := c.dataPoints[i]
		next := c.dataPoints[i+1]

		price := TickToPrice(current.Tick)
		duration := next.Timestamp - current.Timestamp

		if duration > 0 {
			weightedSum += price * float64(duration)
			totalDuration += duration
		}
	}

	if totalDuration == 0 {
		return nil, errors.New("zero total duration")
	}

	twap := weightedSum / float64(totalDuration)

	return &TWAPResult{
		TWAP:        twap,
		TWAPInverse: 1.0 / twap,
		StartBlock:  c.dataPoints[0].BlockNumber,
		EndBlock:    c.dataPoints[len(c.dataPoints)-1].BlockNumber,
		StartTime:   c.dataPoints[0].Timestamp,
		EndTime:     c.dataPoints[len(c.dataPoints)-1].Timestamp,
		DataPoints:  uint32(len(c.dataPoints)),
	}, nil
}

// Clear resets the calculator.
func (c *TWAPCalculator) Clear() {
	c.dataPoints = c.dataPoints[:0]
}

// TickToPrice converts a Uniswap V3 tick to a price.
// price = 1.0001^tick
func TickToPrice(tick int32) float64 {
	return math.Pow(1.0001, float64(tick))
}

// PriceToTick converts a price to the nearest tick.
func PriceToTick(price float64) int32 {
	return int32(math.Log(price) / math.Log(1.0001))
}

// SqrtPriceX96ToPrice converts sqrtPriceX96 to price.
// sqrtPriceX96 = sqrt(price) * 2^96
// price = (sqrtPriceX96 / 2^96)^2
func SqrtPriceX96ToPrice(sqrtPriceX96 *big.Int) float64 {
	if sqrtPriceX96 == nil {
		return 0
	}

	// Convert to float for calculation
	sqrtPriceFloat := new(big.Float).SetInt(sqrtPriceX96)
	q96 := new(big.Float).SetInt(new(big.Int).Lsh(big.NewInt(1), 96))

	// sqrtPrice = sqrtPriceX96 / 2^96
	sqrtPrice := new(big.Float).Quo(sqrtPriceFloat, q96)

	// price = sqrtPrice^2
	price := new(big.Float).Mul(sqrtPrice, sqrtPrice)

	result, _ := price.Float64()
	return result
}

// TickToSqrtPriceX96 converts a tick to sqrtPriceX96.
func TickToSqrtPriceX96(tick int32) *big.Int {
	// sqrtPrice = 1.0001^(tick/2) = sqrt(1.0001^tick)
	sqrtPrice := math.Pow(1.0001, float64(tick)/2.0)

	// sqrtPriceX96 = sqrtPrice * 2^96
	q96 := new(big.Float).SetInt(new(big.Int).Lsh(big.NewInt(1), 96))
	sqrtPriceFloat := new(big.Float).SetFloat64(sqrtPrice)
	result := new(big.Float).Mul(sqrtPriceFloat, q96)

	// Convert to big.Int
	resultInt := new(big.Int)
	result.Int(resultInt)
	return resultInt
}
