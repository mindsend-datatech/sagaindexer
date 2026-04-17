package subscriber

import (
	"context"
	"fmt"
	"math/big"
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

func (m *MockEthClient) BlockByNumber(ctx context.Context, number *big.Int) (*types.Block, error) {
	args := m.Called(ctx, number)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.Block), args.Error(1)
}

func (m *MockEthClient) HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error) {
	args := m.Called(ctx, number)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.Header), args.Error(1)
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
	blockRepo := repository.NewBlockRepository(db)
	pools := []common.Address{
		common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
	}

	mockClient := new(MockEthClient)
	sub := NewSubscriber(mockClient, eventRepo, checkpointRepo, blockRepo, pools)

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
	assert.Equal(t, uint64(19000001), startBlock)
}

func TestSubscriber_Backfill_WithLogs(t *testing.T) {
	sub, mockClient, _ := setupTestSubscriberWithMock(t)
	ctx := context.Background()

	// Data for a mock swap log
	data := make([]byte, 160)
	copy(data[0:32], int256ToBytes(big.NewInt(-1000000)))
	copy(data[32:64], big.NewInt(500000).Bytes())
	copy(data[64:96], big.NewInt(123456).Bytes())
	copy(data[96:128], big.NewInt(1000000).Bytes())
	copy(data[128:160], int256ToBytes(big.NewInt(20000)))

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

	// Mock HeaderByNumber for the decoder
	mockHeader := &types.Header{Time: 12345678, Number: big.NewInt(18000005)}
	mockClient.On("HeaderByNumber", mock.Anything, big.NewInt(18000005)).Return(mockHeader, nil)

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
