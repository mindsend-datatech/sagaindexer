package calculator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdvancedStatsCalculator_CalculateIL(t *testing.T) {
	tests := []struct {
		name     string
		tick0    int32
		tick1    int32
		expected float64 // Expected IL percentage (decimal)
		delta    float64
	}{
		{
			name:     "Price ratio 1 (no change)",
			tick0:    0,
			tick1:    0,
			expected: 0.0,
			delta:    0.0001,
		},
		{
			name:     "Price ratio 2 (tick jump to ~6931)",
			tick0:    0,
			tick1:    6932,   // 1.0001^6932 ≈ 2.0
			expected: -0.057, // IL for 2x is approx -5.7%
			delta:    0.001,
		},
		{
			name:     "Price ratio 4 (tick jump to ~13863)",
			tick0:    0,
			tick1:    13864, // 1.0001^13864 ≈ 4.0
			expected: -0.2,   // IL for 4x is exactly -20%
			delta:    0.001,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dataPoints := []DataPoint{
				{BlockNumber: 100, Tick: tt.tick0, Timestamp: 1000},
				{BlockNumber: 200, Tick: tt.tick1, Timestamp: 2000},
			}
			calc := NewAdvancedStatsCalculator(dataPoints)
			stats := calc.Calculate(1000, 1000)
			assert.InDelta(t, tt.expected, stats.ImpermanentLoss, tt.delta)
		})
	}
}

func TestAdvancedStatsCalculator_CalculateVolatility(t *testing.T) {
	t.Run("Stable series", func(t *testing.T) {
		dataPoints := []DataPoint{
			{BlockNumber: 1, Tick: 0, Timestamp: 10},
			{BlockNumber: 2, Tick: 0, Timestamp: 20},
			{BlockNumber: 3, Tick: 0, Timestamp: 30},
		}
		calc := NewAdvancedStatsCalculator(dataPoints)
		stats := calc.Calculate(1000, 1000)
		assert.Equal(t, 0.0, stats.Volatility)
	})

	t.Run("Volatile series", func(t *testing.T) {
		dataPoints := []DataPoint{
			{BlockNumber: 1, Tick: 0, Timestamp: 10},
			{BlockNumber: 2, Tick: 100, Timestamp: 20},  // Jump up
			{BlockNumber: 3, Tick: -100, Timestamp: 30}, // Jump down
		}
		calc := NewAdvancedStatsCalculator(dataPoints)
		stats := calc.Calculate(1000, 1000)
		assert.True(t, stats.Volatility > 0)
	})
}

func TestAdvancedStatsCalculator_CalculateArbitrageIntensity(t *testing.T) {
	t.Run("No arbitrage intensity (smooth transitions)", func(t *testing.T) {
		dataPoints := []DataPoint{
			{BlockNumber: 1, Tick: 0, Timestamp: 10},
			{BlockNumber: 2, Tick: 10, Timestamp: 20},
			{BlockNumber: 3, Tick: 20, Timestamp: 30},
		}
		calc := NewAdvancedStatsCalculator(dataPoints)
		stats := calc.Calculate(1000, 1000)
		assert.Equal(t, 0.0, stats.ArbitrageIntensity)
	})

	t.Run("High arbitrage intensity (spikes)", func(t *testing.T) {
		dataPoints := []DataPoint{
			{BlockNumber: 1, Tick: 0, Timestamp: 10},
			{BlockNumber: 2, Tick: 1000, Timestamp: 20}, // Spike
			{BlockNumber: 3, Tick: 0, Timestamp: 30},
			{BlockNumber: 4, Tick: 1000, Timestamp: 40}, // Spike
			{BlockNumber: 5, Tick: 0, Timestamp: 50},
			{BlockNumber: 6, Tick: 1000, Timestamp: 60}, // Spike
		}
		calc := NewAdvancedStatsCalculator(dataPoints)
		stats := calc.Calculate(1000, 1000)
		// 5 intervals, 3 spikes -> 3/6 = 0.5 intensity in current logic
		assert.True(t, stats.ArbitrageIntensity >= 0.5, "Intensity should be flagged for consistent spikes")
	})
}

func TestAdvancedStatsCalculator_CalculateEfficiency(t *testing.T) {
	dataPoints := []DataPoint{
		{BlockNumber: 1, Tick: 0, Timestamp: 10},
		{BlockNumber: 2, Tick: 0, Timestamp: 20},
	}
	calc := NewAdvancedStatsCalculator(dataPoints)
	
	t.Run("Normal efficiency", func(t *testing.T) {
		stats := calc.Calculate(1000.0, 500.0) // Volume 1000 / Liquidity 500
		assert.Equal(t, 2.0, stats.CapitalEfficiency)
	})

	t.Run("Zero liquidity", func(t *testing.T) {
		stats := calc.Calculate(1000.0, 0.0)
		assert.Equal(t, 0.0, stats.CapitalEfficiency)
	})
}
