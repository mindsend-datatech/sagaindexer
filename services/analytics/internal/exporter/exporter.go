package exporter

import (
	"context"
	"log"
	"math/big"
	"time"

	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	"sagaindexer/services/analytics/internal/calculator"
	"sagaindexer/services/analytics/internal/metadata"
	"sagaindexer/shared/metrics"

	"github.com/ethereum/go-ethereum/common"
)

// MetricsExporter periodically updates Prometheus gauges with pool analytics.
type MetricsExporter struct {
	trackerClient  trackerv1.TrackerServiceClient
	metadataClient *metadata.Client
	pools          []string
	interval       time.Duration
}

// NewMetricsExporter creates a new metrics exporter.
func NewMetricsExporter(trackerClient trackerv1.TrackerServiceClient, metadataClient *metadata.Client, pools []string, interval time.Duration) *MetricsExporter {
	return &MetricsExporter{
		trackerClient:  trackerClient,
		metadataClient: metadataClient,
		pools:          pools,
		interval:       interval,
	}
}

// Start begins the periodic export process.
func (e *MetricsExporter) Start(ctx context.Context) {
	log.Printf("Starting Metrics Exporter for %d pools every %v", len(e.pools), e.interval)
	
	ticker := time.NewTicker(e.interval)
	defer ticker.Stop()

	// Initial run
	e.export(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.export(ctx)
		}
	}
}

func (e *MetricsExporter) export(ctx context.Context) {
	for _, pool := range e.pools {
		if err := e.exportPool(ctx, pool); err != nil {
			log.Printf("Error exporting metrics for pool %s: %v", pool, err)
		}
	}
}

func (e *MetricsExporter) exportPool(ctx context.Context, pool string) error {
	// Calculate 24h window
	const blocksPerDay = 7200 // 24 * 3600 / 12
	
	// Get current block
	cpResp, err := e.trackerClient.GetCheckpoints(ctx, &trackerv1.GetCheckpointsRequest{})
	if err != nil {
		return err
	}

	var endBlock uint64
	for _, cp := range cpResp.Checkpoints {
		if cp.PoolAddress == pool && cp.BlockNumber > endBlock {
			endBlock = cp.BlockNumber
		}
	}

	if endBlock == 0 {
		return nil // No data yet
	}

	fromBlock := uint64(0)
	if endBlock > blocksPerDay {
		fromBlock = endBlock - blocksPerDay
	}

	// Fetch events
	eventsResp, err := e.trackerClient.GetEvents(ctx, &trackerv1.GetEventsRequest{
		PoolAddress: pool,
		FromBlock:   fromBlock,
		ToBlock:     endBlock,
	})
	if err != nil {
		return err
	}

	// Calculate stats
	statsCalc := calculator.NewStatsCalculator()
	advancedPoints := make([]calculator.DataPoint, 0)

	for _, event := range eventsResp.Events {
		switch e := event.Event.(type) {
		case *trackerv1.PoolEvent_Swap:
			a0, _ := new(big.Int).SetString(e.Swap.Amount0, 10)
			a1, _ := new(big.Int).SetString(e.Swap.Amount1, 10)
			statsCalc.AddSwap(a0, a1)
			
			advancedPoints = append(advancedPoints, calculator.DataPoint{
				BlockNumber: e.Swap.BlockNumber,
				Tick:        e.Swap.Tick,
				Timestamp:   e.Swap.Timestamp,
			})
		}
	}

	stats := statsCalc.GetStats()
	
	// Fetch metadata for scaling and labeling
	meta, err := e.metadataClient.GetPoolMetadata(ctx, common.HexToAddress(pool))
	if err != nil {
		log.Printf("Warning: could not fetch metadata for pool %s: %v", pool, err)
		// Continue with raw values if metadata fails
		metrics.SetPoolAdvancedMetrics(pool, "??", "??", pool, 0, 0, 0, 0, 0)
		return nil
	}

	// Scale volume to human readable
	v0Float := metadata.ScaleValue(stats.Volume0, meta.Token0.Decimals)

	// Calculate advanced stats
	advCalc := calculator.NewAdvancedStatsCalculator(advancedPoints)
	// We use the scaled volume for efficiency calculation
	advStats := advCalc.Calculate(v0Float, 1.0) 

	// Update Prometheus with human readable values and labels
	metrics.SetPoolAdvancedMetrics(
		pool,
		meta.Token0.Symbol,
		meta.Token1.Symbol,
		meta.Name,
		advStats.ImpermanentLoss,
		advStats.Volatility,
		advStats.ArbitrageIntensity,
		advStats.CapitalEfficiency,
		v0Float,
	)

	return nil
}
