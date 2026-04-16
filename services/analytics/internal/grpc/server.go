package grpc

import (
	"context"
	"fmt"
	"math/big"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"
	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	"sagaindexer/services/analytics/internal/calculator"

	"github.com/ethereum/go-ethereum/common"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Server implements the AnalyticsService gRPC server.
type Server struct {
	analyticsv1.UnimplementedAnalyticsServiceServer
	trackerClient trackerv1.TrackerServiceClient
}

// NewServer creates a new AnalyticsService gRPC server.
func NewServer(trackerClient trackerv1.TrackerServiceClient) *Server {
	return &Server{
		trackerClient: trackerClient,
	}
}

// GetTWAP calculates Time-Weighted Average Price for a pool.
func (s *Server) GetTWAP(ctx context.Context, req *analyticsv1.TWAPRequest) (*analyticsv1.TWAPResponse, error) {
	if !common.IsHexAddress(req.PoolAddress) {
		return nil, status.Error(codes.InvalidArgument, "invalid pool address")
	}

	if s.trackerClient == nil {
		return nil, status.Error(codes.FailedPrecondition, "tracker client not configured")
	}

	// Calculate block range
	blocks := timeRangeToBlocks(req.TimeRange)
	endBlock := req.EndBlock
	if endBlock == 0 {
		// Get current block from checkpoints
		cpResp, err := s.trackerClient.GetCheckpoints(ctx, &trackerv1.GetCheckpointsRequest{})
		if err != nil {
			return nil, status.Errorf(codes.Internal, "get checkpoints: %v", err)
		}
		for _, cp := range cpResp.Checkpoints {
			if cp.PoolAddress == req.PoolAddress && cp.BlockNumber > endBlock {
				endBlock = cp.BlockNumber
			}
		}
		if endBlock == 0 {
			return nil, status.Error(codes.NotFound, "no checkpoint found for pool")
		}
	}

	fromBlock := endBlock - blocks
	if fromBlock > endBlock {
		fromBlock = 0
	}

	// Fetch swap events from tracker
	eventsResp, err := s.trackerClient.GetEvents(ctx, &trackerv1.GetEventsRequest{
		PoolAddress: req.PoolAddress,
		FromBlock:   fromBlock,
		ToBlock:     endBlock,
		EventTypes:  []trackerv1.EventType{trackerv1.EventType_EVENT_TYPE_SWAP},
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "fetch events: %v", err)
	}

	if len(eventsResp.Events) < 2 {
		return nil, status.Error(codes.NotFound, "insufficient swap data for TWAP calculation")
	}

	// Calculate TWAP
	calc := calculator.NewTWAPCalculator()
	for _, event := range eventsResp.Events {
		swap := event.GetSwap()
		if swap == nil {
			continue
		}
		calc.AddDataPoint(calculator.DataPoint{
			BlockNumber: swap.BlockNumber,
			Tick:        swap.Tick,
			Timestamp:   swap.Timestamp,
		})
	}

	result, err := calc.Calculate()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "calculate TWAP: %v", err)
	}

	return &analyticsv1.TWAPResponse{
		PoolAddress:    req.PoolAddress,
		Twap:           fmt.Sprintf("%.18f", result.TWAP),
		TwapInverse:    fmt.Sprintf("%.18f", result.TWAPInverse),
		StartBlock:     result.StartBlock,
		EndBlock:       result.EndBlock,
		StartTimestamp: result.StartTime,
		EndTimestamp:   result.EndTime,
		DataPoints:     result.DataPoints,
	}, nil
}

// GetLiquidityDistribution returns liquidity distribution across tick ranges.
func (s *Server) GetLiquidityDistribution(ctx context.Context, req *analyticsv1.LiquidityDistributionRequest) (*analyticsv1.LiquidityDistributionResponse, error) {
	if !common.IsHexAddress(req.PoolAddress) {
		return nil, status.Error(codes.InvalidArgument, "invalid pool address")
	}

	if s.trackerClient == nil {
		return nil, status.Error(codes.FailedPrecondition, "tracker client not configured")
	}

	// Fetch mint and burn events
	eventsResp, err := s.trackerClient.GetEvents(ctx, &trackerv1.GetEventsRequest{
		PoolAddress: req.PoolAddress,
		FromBlock:   0,
		ToBlock:     ^uint64(0), // Max uint64
		EventTypes: []trackerv1.EventType{
			trackerv1.EventType_EVENT_TYPE_MINT,
			trackerv1.EventType_EVENT_TYPE_BURN,
		},
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "fetch events: %v", err)
	}

	// Calculate liquidity distribution
	calc := calculator.NewLiquidityCalculator()
	var latestBlock uint64
	var currentTick int32

	for _, event := range eventsResp.Events {
		if mint := event.GetMint(); mint != nil {
			liq, _ := new(big.Int).SetString(mint.Amount, 10)
			calc.AddPosition(mint.TickLower, mint.TickUpper, liq)
			if mint.BlockNumber > latestBlock {
				latestBlock = mint.BlockNumber
			}
		}
		if burn := event.GetBurn(); burn != nil {
			liq, _ := new(big.Int).SetString(burn.Amount, 10)
			calc.RemovePosition(burn.TickLower, burn.TickUpper, liq)
			if burn.BlockNumber > latestBlock {
				latestBlock = burn.BlockNumber
			}
		}
	}

	// Get current tick from latest swap
	swapsResp, err := s.trackerClient.GetEvents(ctx, &trackerv1.GetEventsRequest{
		PoolAddress: req.PoolAddress,
		FromBlock:   latestBlock - 100,
		ToBlock:     latestBlock,
		EventTypes:  []trackerv1.EventType{trackerv1.EventType_EVENT_TYPE_SWAP},
	})
	if err == nil && len(swapsResp.Events) > 0 {
		lastSwap := swapsResp.Events[len(swapsResp.Events)-1].GetSwap()
		if lastSwap != nil {
			currentTick = lastSwap.Tick
		}
	}

	numRanges := int(req.RangeTicks)
	if numRanges == 0 {
		numRanges = 20
	}

	result := calc.GetDistribution(currentTick, numRanges)
	result.BlockNumber = latestBlock

	// Convert to proto
	ticks := make([]*analyticsv1.TickLiquidity, 0, len(result.Ticks))
	for _, tick := range result.Ticks {
		ticks = append(ticks, &analyticsv1.TickLiquidity{
			TickLower:  tick.TickLower,
			TickUpper:  tick.TickUpper,
			Liquidity:  tick.Liquidity,
			PriceLower: tick.PriceLower,
			PriceUpper: tick.PriceUpper,
		})
	}

	return &analyticsv1.LiquidityDistributionResponse{
		PoolAddress:    req.PoolAddress,
		CurrentTick:    result.CurrentTick,
		CurrentPrice:   result.CurrentPrice,
		TotalLiquidity: result.TotalLiquidity,
		Ticks:          ticks,
		BlockNumber:    result.BlockNumber,
	}, nil
}

// GetPoolStats returns pool activity statistics.
func (s *Server) GetPoolStats(ctx context.Context, req *analyticsv1.PoolStatsRequest) (*analyticsv1.PoolStatsResponse, error) {
	if !common.IsHexAddress(req.PoolAddress) {
		return nil, status.Error(codes.InvalidArgument, "invalid pool address")
	}

	if s.trackerClient == nil {
		return nil, status.Error(codes.FailedPrecondition, "tracker client not configured")
	}

	// Calculate block range
	blocks := timeRangeToBlocks(req.TimeRange)

	// Get current block from checkpoints
	var endBlock uint64
	cpResp, err := s.trackerClient.GetCheckpoints(ctx, &trackerv1.GetCheckpointsRequest{})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get checkpoints: %v", err)
	}
	for _, cp := range cpResp.Checkpoints {
		if cp.PoolAddress == req.PoolAddress && cp.BlockNumber > endBlock {
			endBlock = cp.BlockNumber
		}
	}
	if endBlock == 0 {
		return nil, status.Error(codes.NotFound, "no checkpoint found for pool")
	}

	fromBlock := endBlock - blocks
	if fromBlock > endBlock {
		fromBlock = 0
	}

	// Fetch all events
	eventsResp, err := s.trackerClient.GetEvents(ctx, &trackerv1.GetEventsRequest{
		PoolAddress: req.PoolAddress,
		FromBlock:   fromBlock,
		ToBlock:     endBlock,
		EventTypes:  []trackerv1.EventType{}, // All types
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "fetch events: %v", err)
	}

	// Calculate stats
	calc := calculator.NewStatsCalculator()
	advancedDataPoints := make([]calculator.DataPoint, 0)
	for _, event := range eventsResp.Events {
		switch e := event.Event.(type) {
		case *trackerv1.PoolEvent_Swap:
			amount0, _ := new(big.Int).SetString(e.Swap.Amount0, 10)
			amount1, _ := new(big.Int).SetString(e.Swap.Amount1, 10)
			calc.AddSwap(amount0, amount1)

			advancedDataPoints = append(advancedDataPoints, calculator.DataPoint{
				BlockNumber: e.Swap.BlockNumber,
				Tick:        e.Swap.Tick,
				Timestamp:   e.Swap.Timestamp,
			})
		case *trackerv1.PoolEvent_Mint:
			amount0, _ := new(big.Int).SetString(e.Mint.Amount0, 10)
			amount1, _ := new(big.Int).SetString(e.Mint.Amount1, 10)
			calc.AddMint(amount0, amount1)
		case *trackerv1.PoolEvent_Burn:
			amount0, _ := new(big.Int).SetString(e.Burn.Amount0, 10)
			amount1, _ := new(big.Int).SetString(e.Burn.Amount1, 10)
			calc.AddBurn(amount0, amount1)
		}
	}

	stats := calc.GetStats()

	// Calculate advanced stats
	advancedCalc := calculator.NewAdvancedStatsCalculator(advancedDataPoints)
	// For efficiency, we need a volume estimate in one of the tokens (using Volume0)
	// and a liquidity estimate (simplified to 1.0 if not easily available here)
	v0Float, _ := new(big.Float).SetInt(stats.Volume0).Float64()
	advancedStats := advancedCalc.Calculate(v0Float, 1.0) // Liquidity normalization simplified

	return &analyticsv1.PoolStatsResponse{
		PoolAddress:        req.PoolAddress,
		SwapCount:          stats.SwapCount,
		MintCount:          stats.MintCount,
		BurnCount:          stats.BurnCount,
		Volume0:            stats.Volume0.String(),
		Volume1:            stats.Volume1.String(),
		Fees0:              stats.Fees0.String(),
		Fees1:              stats.Fees1.String(),
		TimeRange:          req.TimeRange,
		FromBlock:          fromBlock,
		ToBlock:            endBlock,
		ImpermanentLoss:    fmt.Sprintf("%.6f%%", advancedStats.ImpermanentLoss*100),
		Volatility:         fmt.Sprintf("%.6f", advancedStats.Volatility),
		ArbitrageIntensity: fmt.Sprintf("%.4f", advancedStats.ArbitrageIntensity),
		CapitalEfficiency:  fmt.Sprintf("%.4f", advancedStats.CapitalEfficiency),
	}, nil
}

// timeRangeToBlocks converts a time range enum to block count.
// Assumes ~12 second block time on Ethereum.
func timeRangeToBlocks(tr analyticsv1.TimeRange) uint64 {
	const blocksPerHour = 300 // 3600 / 12

	switch tr {
	case analyticsv1.TimeRange_TIME_RANGE_1H:
		return blocksPerHour
	case analyticsv1.TimeRange_TIME_RANGE_24H:
		return blocksPerHour * 24
	case analyticsv1.TimeRange_TIME_RANGE_7D:
		return blocksPerHour * 24 * 7
	case analyticsv1.TimeRange_TIME_RANGE_30D:
		return blocksPerHour * 24 * 30
	default:
		return blocksPerHour // Default to 1 hour
	}
}
