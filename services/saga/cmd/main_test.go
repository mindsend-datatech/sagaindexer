package main

import (
	"context"
	"testing"
	"time"

	"sagaindexer/services/saga/internal/circuitbreaker"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"
	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	"google.golang.org/grpc"
)

type mockTrackerClient struct {
	mock.Mock
	trackerv1.UnimplementedTrackerServiceServer
}

func (m *mockTrackerClient) GetEvents(ctx context.Context, in *trackerv1.GetEventsRequest, opts ...grpc.CallOption) (*trackerv1.GetEventsResponse, error) {
	return &trackerv1.GetEventsResponse{}, nil
}

func (m *mockTrackerClient) GetCheckpoints(ctx context.Context, in *trackerv1.GetCheckpointsRequest, opts ...grpc.CallOption) (*trackerv1.GetCheckpointsResponse, error) {
	return &trackerv1.GetCheckpointsResponse{}, nil
}

func (m *mockTrackerClient) StreamEvents(ctx context.Context, in *trackerv1.StreamEventsRequest, opts ...grpc.CallOption) (trackerv1.TrackerService_StreamEventsClient, error) {
	return nil, nil
}

type mockAnalyticsClient struct {
	mock.Mock
	analyticsv1.UnimplementedAnalyticsServiceServer
}

func (m *mockAnalyticsClient) GetPoolStats(ctx context.Context, in *analyticsv1.PoolStatsRequest, opts ...grpc.CallOption) (*analyticsv1.PoolStatsResponse, error) {
	return &analyticsv1.PoolStatsResponse{}, nil
}

func (m *mockAnalyticsClient) GetTWAP(ctx context.Context, in *analyticsv1.TWAPRequest, opts ...grpc.CallOption) (*analyticsv1.TWAPResponse, error) {
	return &analyticsv1.TWAPResponse{}, nil
}

func (m *mockAnalyticsClient) GetLiquidityDistribution(ctx context.Context, in *analyticsv1.LiquidityDistributionRequest, opts ...grpc.CallOption) (*analyticsv1.LiquidityDistributionResponse, error) {
	return &analyticsv1.LiquidityDistributionResponse{}, nil
}

func TestCreateBlockProcessingSaga(t *testing.T) {
	cb := circuitbreaker.New("test", circuitbreaker.Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	tracker := new(mockTrackerClient)
	analytics := new(mockAnalyticsClient)
	saga := createBlockProcessingSaga(cb, tracker, analytics)

	assert.Equal(t, "pool-health-check", saga.Name())
}

func TestBlockProcessingSaga_Execute(t *testing.T) {
	cb := circuitbreaker.New("test", circuitbreaker.Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	tracker := new(mockTrackerClient)
	analytics := new(mockAnalyticsClient)
	saga := createBlockProcessingSaga(cb, tracker, analytics)

	err := saga.Execute(context.Background())
	require.NoError(t, err)

	assert.Equal(t, "completed", saga.State().String())
}

func TestBlockProcessingSaga_GetLog(t *testing.T) {
	cb := circuitbreaker.New("test", circuitbreaker.Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	tracker := new(mockTrackerClient)
	analytics := new(mockAnalyticsClient)
	saga := createBlockProcessingSaga(cb, tracker, analytics)
	_ = saga.Execute(context.Background())

	logs := saga.GetLog()

	// Should have 2 successful steps
	assert.Len(t, logs, 2)
	for _, log := range logs {
		assert.True(t, log.Success)
	}
}
