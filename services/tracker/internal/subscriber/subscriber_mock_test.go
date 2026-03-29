package subscriber

import (
	"context"
	"fmt"
	"testing"

	"sagaindexer/services/tracker/internal/repository"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockEthClient is a mock of subscriber.EthClient
type MockEthClient struct {
	mock.Mock
}

func (m *MockEthClient) FilterLogs(ctx context.Context, q ethereum.FilterQuery) ([]types.Log, error) {
	args := m.Called(ctx, q)
	return args.Get(0).([]types.Log), args.Error(1)
}

func (m *MockEthClient) BlockNumber(ctx context.Context) (uint64, error) {
	args := m.Called(ctx)
	return args.Get(0).(uint64), args.Error(1)
}

func (m *MockEthClient) Close() {
	m.Called()
}

func (m *MockEthClient) SubscribeFilterLogs(ctx context.Context, q ethereum.FilterQuery, ch chan<- types.Log) (ethereum.Subscription, error) {
	args := m.Called(ctx, q, ch)
	return args.Get(0).(ethereum.Subscription), args.Error(1)
}

func setupTestSubscriberWithMock(t *testing.T) (*Subscriber, *MockEthClient, *repository.DB) {
	db, err := repository.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	eventRepo := repository.NewEventRepository(db)
	checkpointRepo := repository.NewCheckpointRepository(db)
	pools := []common.Address{
		common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
	}

	mockClient := new(MockEthClient)
	sub := NewSubscriber(mockClient, eventRepo, checkpointRepo, pools)

	return sub, mockClient, db
}

func TestSubscriber_Backfill_Success(t *testing.T) {
	sub, mockClient, _ := setupTestSubscriberWithMock(t)
	ctx := context.Background()

	// Mock FilterLogs for a single chunk
	mockClient.On("FilterLogs", ctx, mock.Anything).Return([]types.Log{}, nil)

	err := sub.Backfill(ctx, 18000000, 18000010)
	require.NoError(t, err)

	// Verify checkpoints were saved
	cp, err := sub.checkpointRepo.Get(sub.pools[0])
	require.NoError(t, err)
	assert.Equal(t, uint64(18000010), cp.BlockNumber)
}

func TestSubscriber_GetStartBlock_DefaultToCurrent(t *testing.T) {
	sub, mockClient, _ := setupTestSubscriberWithMock(t)
	ctx := context.Background()

	mockClient.On("BlockNumber", ctx).Return(uint64(19000000), nil)

	startBlock, err := sub.GetStartBlock(ctx, 0)
	require.NoError(t, err)
	assert.Equal(t, uint64(19000000), startBlock)
}

func TestSubscriber_Backfill_WithLogs(t *testing.T) {
	sub, mockClient, _ := setupTestSubscriberWithMock(t)
	ctx := context.Background()

	// Data for a mock swap log
	data := make([]byte, 160)
	// (Filling with some values is optional for this test, as we tested decoding elsewhere)

	logs := []types.Log{
		{
			Address: sub.pools[0],
			Topics: []common.Hash{
				SwapEventSig,
				common.HexToHash("0x000000000000000000000000E592427A0AEce92De3Edee1F18E0157C05861564"),
				common.HexToHash("0x000000000000000000000000Def1C0ded9bec7F1a1670819833240f027b25EfF"),
			},
			Data:        data,
			BlockNumber: 18000005,
			TxHash:      common.HexToHash("0x1234"),
			Index:       1,
		},
	}

	mockClient.On("FilterLogs", ctx, mock.Anything).Return(logs, nil)

	err := sub.Backfill(ctx, 18000000, 18000010)
	require.NoError(t, err)

	// Verify swap count
	count, _ := sub.eventRepo.CountSwapsByPool(sub.pools[0])
	assert.Equal(t, 1, count)
}

func TestSubscriber_Backfill_RPCError(t *testing.T) {
	sub, mockClient, _ := setupTestSubscriberWithMock(t)
	ctx := context.Background()

	mockClient.On("FilterLogs", ctx, mock.Anything).Return([]types.Log{}, fmt.Errorf("RPC timeout"))

	err := sub.Backfill(ctx, 18000000, 18000010)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "RPC timeout")
}
