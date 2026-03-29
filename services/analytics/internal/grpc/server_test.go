package grpc

import (
	"context"
	"errors"
	"testing"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"
	trackerv1 "sagaindexer/gen/proto/tracker/v1"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

// MockTrackerClient is a mock of TrackerServiceClient
type MockTrackerClient struct {
	mock.Mock
}

func (m *MockTrackerClient) GetEvents(ctx context.Context, in *trackerv1.GetEventsRequest, opts ...grpc.CallOption) (*trackerv1.GetEventsResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*trackerv1.GetEventsResponse), args.Error(1)
}

func (m *MockTrackerClient) StreamEvents(ctx context.Context, in *trackerv1.StreamEventsRequest, opts ...grpc.CallOption) (trackerv1.TrackerService_StreamEventsClient, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(trackerv1.TrackerService_StreamEventsClient), args.Error(1)
}

func (m *MockTrackerClient) GetCheckpoints(ctx context.Context, in *trackerv1.GetCheckpointsRequest, opts ...grpc.CallOption) (*trackerv1.GetCheckpointsResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*trackerv1.GetCheckpointsResponse), args.Error(1)
}

func TestServer_GetPoolStats_Success(t *testing.T) {
	mockTracker := new(MockTrackerClient)
	server := NewServer(mockTracker)
	ctx := context.Background()
	poolAddr := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"

	// Mock GetCheckpoints
	mockTracker.On("GetCheckpoints", ctx, mock.Anything).Return(&trackerv1.GetCheckpointsResponse{
		Checkpoints: []*trackerv1.CheckpointInfo{
			{PoolAddress: poolAddr, BlockNumber: 1000},
		},
	}, nil)

	// Mock GetEvents
	mockTracker.On("GetEvents", ctx, mock.MatchedBy(func(req *trackerv1.GetEventsRequest) bool {
		return req.PoolAddress == poolAddr
	})).Return(&trackerv1.GetEventsResponse{
		Events: []*trackerv1.PoolEvent{
			{
				Event: &trackerv1.PoolEvent_Swap{
					Swap: &trackerv1.SwapEvent{
						Amount0: "100",
						Amount1: "-50",
					},
				},
			},
		},
	}, nil)

	req := &analyticsv1.PoolStatsRequest{
		PoolAddress: poolAddr,
		TimeRange:   analyticsv1.TimeRange_TIME_RANGE_1H,
	}

	resp, err := server.GetPoolStats(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, uint64(1), resp.SwapCount)
	assert.Equal(t, "100", resp.Volume0)
}

func TestServer_GetTWAP_Success(t *testing.T) {
	mockTracker := new(MockTrackerClient)
	server := NewServer(mockTracker)
	ctx := context.Background()
	poolAddr := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"

	// Mock GetCheckpoints
	mockTracker.On("GetCheckpoints", ctx, mock.Anything).Return(&trackerv1.GetCheckpointsResponse{
		Checkpoints: []*trackerv1.CheckpointInfo{
			{PoolAddress: poolAddr, BlockNumber: 1000},
		},
	}, nil)

	// Mock GetEvents
	mockTracker.On("GetEvents", ctx, mock.Anything).Return(&trackerv1.GetEventsResponse{
		Events: []*trackerv1.PoolEvent{
			{
				Event: &trackerv1.PoolEvent_Swap{
					Swap: &trackerv1.SwapEvent{
						BlockNumber: 900,
						Tick:        100,
						Timestamp:   1000000,
					},
				},
			},
			{
				Event: &trackerv1.PoolEvent_Swap{
					Swap: &trackerv1.SwapEvent{
						BlockNumber: 1000,
						Tick:        110,
						Timestamp:   1001200,
					},
				},
			},
		},
	}, nil)

	req := &analyticsv1.TWAPRequest{
		PoolAddress: poolAddr,
		TimeRange:   analyticsv1.TimeRange_TIME_RANGE_1H,
	}

	resp, err := server.GetTWAP(ctx, req)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Twap)
}

func TestServer_GetTWAP_InsufficientData(t *testing.T) {
	mockTracker := new(MockTrackerClient)
	server := NewServer(mockTracker)
	ctx := context.Background()
	poolAddr := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"

	mockTracker.On("GetCheckpoints", ctx, mock.Anything).Return(&trackerv1.GetCheckpointsResponse{
		Checkpoints: []*trackerv1.CheckpointInfo{{PoolAddress: poolAddr, BlockNumber: 1000}},
	}, nil)

	mockTracker.On("GetEvents", ctx, mock.Anything).Return(&trackerv1.GetEventsResponse{
		Events: []*trackerv1.PoolEvent{
			{Event: &trackerv1.PoolEvent_Swap{Swap: &trackerv1.SwapEvent{BlockNumber: 900}}},
		},
	}, nil)

	req := &analyticsv1.TWAPRequest{PoolAddress: poolAddr}
	_, err := server.GetTWAP(ctx, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient swap data")
}

func TestServer_GetLiquidityDistribution_Success(t *testing.T) {
	mockTracker := new(MockTrackerClient)
	server := NewServer(mockTracker)
	ctx := context.Background()
	poolAddr := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"

	// Mock GetEvents for Mint/Burn
	mockTracker.On("GetEvents", ctx, mock.MatchedBy(func(req *trackerv1.GetEventsRequest) bool {
		return len(req.EventTypes) > 1 // Mint and Burn
	})).Return(&trackerv1.GetEventsResponse{
		Events: []*trackerv1.PoolEvent{
			{
				Event: &trackerv1.PoolEvent_Mint{
					Mint: &trackerv1.MintEvent{
						TickLower: -100,
						TickUpper: 100,
						Amount:    "1000000",
					},
				},
			},
		},
	}, nil)

	// Mock GetEvents for current tick (last swap)
	mockTracker.On("GetEvents", ctx, mock.MatchedBy(func(req *trackerv1.GetEventsRequest) bool {
		return len(req.EventTypes) == 1 && req.EventTypes[0] == trackerv1.EventType_EVENT_TYPE_SWAP
	})).Return(&trackerv1.GetEventsResponse{
		Events: []*trackerv1.PoolEvent{
			{
				Event: &trackerv1.PoolEvent_Swap{
					Swap: &trackerv1.SwapEvent{Tick: 50},
				},
			},
		},
	}, nil)

	req := &analyticsv1.LiquidityDistributionRequest{
		PoolAddress: poolAddr,
		RangeTicks:  10,
	}

	resp, err := server.GetLiquidityDistribution(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, int32(50), resp.CurrentTick)
}

func TestServer_GetCheckpoints_Error(t *testing.T) {
	mockTracker := new(MockTrackerClient)
	server := NewServer(mockTracker)
	ctx := context.Background()
	poolAddr := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"

	mockTracker.On("GetCheckpoints", ctx, mock.Anything).Return(nil, errors.New("rpc error"))

	req := &analyticsv1.PoolStatsRequest{PoolAddress: poolAddr}
	_, err := server.GetPoolStats(ctx, req)
	assert.Error(t, err)
}

func TestServer_NoCheckpoint_Error(t *testing.T) {
	mockTracker := new(MockTrackerClient)
	server := NewServer(mockTracker)
	ctx := context.Background()
	poolAddr := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"

	mockTracker.On("GetCheckpoints", ctx, mock.Anything).Return(&trackerv1.GetCheckpointsResponse{
		Checkpoints: []*trackerv1.CheckpointInfo{},
	}, nil)

	req := &analyticsv1.PoolStatsRequest{PoolAddress: poolAddr}
	_, err := server.GetPoolStats(ctx, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no checkpoint found")
}

func TestServer_GetEvents_Error(t *testing.T) {
	mockTracker := new(MockTrackerClient)
	server := NewServer(mockTracker)
	ctx := context.Background()
	poolAddr := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"

	mockTracker.On("GetCheckpoints", ctx, mock.Anything).Return(&trackerv1.GetCheckpointsResponse{
		Checkpoints: []*trackerv1.CheckpointInfo{{PoolAddress: poolAddr, BlockNumber: 1000}},
	}, nil)

	mockTracker.On("GetEvents", ctx, mock.Anything).Return(nil, errors.New("rpc error"))

	req := &analyticsv1.PoolStatsRequest{PoolAddress: poolAddr}
	_, err := server.GetPoolStats(ctx, req)
	assert.Error(t, err)
}
