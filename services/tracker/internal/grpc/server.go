package grpc

import (
	"context"
	"sort"

	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	"sagaindexer/services/tracker/internal/domain"
	"sagaindexer/services/tracker/internal/repository"

	"github.com/ethereum/go-ethereum/common"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Server implements the TrackerService gRPC server.
type Server struct {
	trackerv1.UnimplementedTrackerServiceServer
	eventRepo      *repository.EventRepository
	checkpointRepo *repository.CheckpointRepository
}

// NewServer creates a new TrackerService gRPC server.
func NewServer(eventRepo *repository.EventRepository, checkpointRepo *repository.CheckpointRepository) *Server {
	return &Server{
		eventRepo:      eventRepo,
		checkpointRepo: checkpointRepo,
	}
}

// GetEvents retrieves historical events for a pool within a block range.
func (s *Server) GetEvents(ctx context.Context, req *trackerv1.GetEventsRequest) (*trackerv1.GetEventsResponse, error) {
	if !common.IsHexAddress(req.PoolAddress) {
		return nil, status.Error(codes.InvalidArgument, "invalid pool address")
	}

	pool := common.HexToAddress(req.PoolAddress)
	fromBlock := req.FromBlock
	toBlock := req.ToBlock

	// Determine which event types to fetch
	eventTypes := req.EventTypes
	if len(eventTypes) == 0 {
		// Fetch all types if none specified
		eventTypes = []trackerv1.EventType{
			trackerv1.EventType_EVENT_TYPE_SWAP,
			trackerv1.EventType_EVENT_TYPE_MINT,
			trackerv1.EventType_EVENT_TYPE_BURN,
		}
	}

	var events []*trackerv1.PoolEvent

	for _, eventType := range eventTypes {
		switch eventType {
		case trackerv1.EventType_EVENT_TYPE_SWAP:
			swaps, err := s.eventRepo.GetSwapsByPool(pool, fromBlock, toBlock)
			if err != nil {
				return nil, status.Errorf(codes.Internal, "fetch swaps: %v", err)
			}
			for _, swap := range swaps {
				events = append(events, swapToProto(&swap))
			}

		case trackerv1.EventType_EVENT_TYPE_MINT:
			mints, err := s.eventRepo.GetMintsByPool(pool, fromBlock, toBlock)
			if err != nil {
				return nil, status.Errorf(codes.Internal, "fetch mints: %v", err)
			}
			for _, mint := range mints {
				events = append(events, mintToProto(&mint))
			}

		case trackerv1.EventType_EVENT_TYPE_BURN:
			burns, err := s.eventRepo.GetBurnsByPool(pool, fromBlock, toBlock)
			if err != nil {
				return nil, status.Errorf(codes.Internal, "fetch burns: %v", err)
			}
			for _, burn := range burns {
				events = append(events, burnToProto(&burn))
			}
		}
	}

	// Sort events by block number and log index
	sort.Slice(events, func(i, j int) bool {
		blockI := getBlockNumber(events[i])
		blockJ := getBlockNumber(events[j])
		if blockI != blockJ {
			return blockI < blockJ
		}
		return getLogIndex(events[i]) < getLogIndex(events[j])
	})

	return &trackerv1.GetEventsResponse{Events: events}, nil
}

// StreamEvents subscribes to real-time events (not implemented yet).
func (s *Server) StreamEvents(req *trackerv1.StreamEventsRequest, stream grpc.ServerStreamingServer[trackerv1.PoolEvent]) error {
	return status.Error(codes.Unimplemented, "streaming not implemented")
}

// GetCheckpoints returns the current indexing progress for all pools.
func (s *Server) GetCheckpoints(ctx context.Context, req *trackerv1.GetCheckpointsRequest) (*trackerv1.GetCheckpointsResponse, error) {
	checkpoints, err := s.checkpointRepo.GetAll()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "fetch checkpoints: %v", err)
	}

	protoCheckpoints := make([]*trackerv1.CheckpointInfo, 0, len(checkpoints))
	for _, cp := range checkpoints {
		protoCheckpoints = append(protoCheckpoints, &trackerv1.CheckpointInfo{
			PoolAddress: cp.PoolAddress.Hex(),
			BlockNumber: cp.BlockNumber,
			UpdatedAt:   cp.UpdatedAt.Unix(),
		})
	}

	return &trackerv1.GetCheckpointsResponse{Checkpoints: protoCheckpoints}, nil
}

// swapToProto converts a domain SwapEvent to a proto PoolEvent.
func swapToProto(swap *domain.SwapEvent) *trackerv1.PoolEvent {
	return &trackerv1.PoolEvent{
		Type: trackerv1.EventType_EVENT_TYPE_SWAP,
		Event: &trackerv1.PoolEvent_Swap{
			Swap: &trackerv1.SwapEvent{
				PoolAddress:  swap.PoolAddress.Hex(),
				BlockNumber:  swap.BlockNumber,
				TxHash:       swap.TxHash.Hex(),
				LogIndex:     uint32(swap.LogIndex),
				Sender:       swap.Sender.Hex(),
				Recipient:    swap.Recipient.Hex(),
				Amount0:      swap.Amount0.String(),
				Amount1:      swap.Amount1.String(),
				SqrtPriceX96: swap.SqrtPriceX96.String(),
				Liquidity:    swap.Liquidity.String(),
				Tick:         swap.Tick,
			},
		},
	}
}

// mintToProto converts a domain MintEvent to a proto PoolEvent.
func mintToProto(mint *domain.MintEvent) *trackerv1.PoolEvent {
	return &trackerv1.PoolEvent{
		Type: trackerv1.EventType_EVENT_TYPE_MINT,
		Event: &trackerv1.PoolEvent_Mint{
			Mint: &trackerv1.MintEvent{
				PoolAddress: mint.PoolAddress.Hex(),
				BlockNumber: mint.BlockNumber,
				TxHash:      mint.TxHash.Hex(),
				LogIndex:    uint32(mint.LogIndex),
				Sender:      mint.Sender.Hex(),
				Owner:       mint.Owner.Hex(),
				TickLower:   mint.TickLower,
				TickUpper:   mint.TickUpper,
				Amount:      mint.Amount.String(),
				Amount0:     mint.Amount0.String(),
				Amount1:     mint.Amount1.String(),
			},
		},
	}
}

// burnToProto converts a domain BurnEvent to a proto PoolEvent.
func burnToProto(burn *domain.BurnEvent) *trackerv1.PoolEvent {
	return &trackerv1.PoolEvent{
		Type: trackerv1.EventType_EVENT_TYPE_BURN,
		Event: &trackerv1.PoolEvent_Burn{
			Burn: &trackerv1.BurnEvent{
				PoolAddress: burn.PoolAddress.Hex(),
				BlockNumber: burn.BlockNumber,
				TxHash:      burn.TxHash.Hex(),
				LogIndex:    uint32(burn.LogIndex),
				Owner:       burn.Owner.Hex(),
				TickLower:   burn.TickLower,
				TickUpper:   burn.TickUpper,
				Amount:      burn.Amount.String(),
				Amount0:     burn.Amount0.String(),
				Amount1:     burn.Amount1.String(),
			},
		},
	}
}

// getBlockNumber extracts block number from a PoolEvent.
func getBlockNumber(event *trackerv1.PoolEvent) uint64 {
	switch e := event.Event.(type) {
	case *trackerv1.PoolEvent_Swap:
		return e.Swap.BlockNumber
	case *trackerv1.PoolEvent_Mint:
		return e.Mint.BlockNumber
	case *trackerv1.PoolEvent_Burn:
		return e.Burn.BlockNumber
	}
	return 0
}

// getLogIndex extracts log index from a PoolEvent.
func getLogIndex(event *trackerv1.PoolEvent) uint32 {
	switch e := event.Event.(type) {
	case *trackerv1.PoolEvent_Swap:
		return e.Swap.LogIndex
	case *trackerv1.PoolEvent_Mint:
		return e.Mint.LogIndex
	case *trackerv1.PoolEvent_Burn:
		return e.Burn.LogIndex
	}
	return 0
}
