package subscriber

import (
	"context"
	"fmt"
	"math/big"
	"testing"
	"time"

	"sagaindexer/services/tracker/internal/domain"
	"sagaindexer/services/tracker/internal/repository"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func setupTestSubscriber(t *testing.T) (*Subscriber, *MockEthClient, *repository.DB) {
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

func TestSubscriber_ProcessLog_Swap(t *testing.T) {
	sub, mockClient, _ := setupTestSubscriber(t)

	mockHeader := &types.Header{Time: 1234567890, Number: big.NewInt(18000000)}
	mockClient.On("HeaderByNumber", mock.Anything, big.NewInt(18000000)).Return(mockHeader, nil)

	// Create valid swap log
	data := make([]byte, 160)
	copy(data[0:32], int256ToBytes(big.NewInt(-1000000)))
	copy(data[32:64], big.NewInt(500000000000000000).FillBytes(make([]byte, 32)))
	copy(data[64:96], big.NewInt(1234567890123456789).FillBytes(make([]byte, 32)))
	copy(data[96:128], big.NewInt(1000000000000).FillBytes(make([]byte, 32)))
	copy(data[128:160], int256ToBytes(big.NewInt(-200000)))

	log := types.Log{
		Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		Topics: []common.Hash{
			SwapEventSig,
			common.HexToHash("0x000000000000000000000000E592427A0AEce92De3Edee1F18E0157C05861564"),
			common.HexToHash("0x000000000000000000000000Def1C0ded9bec7F1a1670819833240f027b25EfF"),
		},
		Data:        data,
		BlockNumber: 18000000,
		TxHash:      common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
		Index:       5,
	}

	err := sub.processLog(log)
	require.NoError(t, err)

	// Verify event was stored
	count, err := sub.eventRepo.CountSwapsByPool(sub.pools[0])
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestSubscriber_ProcessLog_Mint(t *testing.T) {
	sub, mockClient, _ := setupTestSubscriber(t)

	mockHeader := &types.Header{Time: 1234567891, Number: big.NewInt(18000001)}
	mockClient.On("HeaderByNumber", mock.Anything, big.NewInt(18000001)).Return(mockHeader, nil)

	// Create valid mint log
	data := make([]byte, 128)
	copy(data[12:32], common.HexToAddress("0xC36442b4a4522E871399CD717aBDD847Ab11FE88").Bytes())
	copy(data[32:64], big.NewInt(5000000000000).FillBytes(make([]byte, 32)))
	copy(data[64:96], big.NewInt(1000000).FillBytes(make([]byte, 32)))
	copy(data[96:128], big.NewInt(500000000000000000).FillBytes(make([]byte, 32)))

	log := types.Log{
		Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		Topics: []common.Hash{
			MintEventSig,
			common.HexToHash("0x000000000000000000000000Def1C0ded9bec7F1a1670819833240f027b25EfF"),
			common.BigToHash(big.NewInt(-887220)),
			common.BigToHash(big.NewInt(887220)),
		},
		Data:        data,
		BlockNumber: 18000001,
		TxHash:      common.HexToHash("0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890"),
		Index:       2,
	}

	err := sub.processLog(log)
	require.NoError(t, err)

	// Verify event was stored
	count, err := sub.eventRepo.CountMintsByPool(sub.pools[0])
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestSubscriber_ProcessLog_IgnoresDuplicates(t *testing.T) {
	sub, mockClient, _ := setupTestSubscriber(t)

	mockHeader := &types.Header{Time: 1234567890, Number: big.NewInt(18000000)}
	mockClient.On("HeaderByNumber", mock.Anything, big.NewInt(18000000)).Return(mockHeader, nil)

	data := make([]byte, 160)
	copy(data[0:32], int256ToBytes(big.NewInt(-1000000)))
	copy(data[32:64], big.NewInt(500000000000000000).FillBytes(make([]byte, 32)))
	copy(data[64:96], big.NewInt(1234567890123456789).FillBytes(make([]byte, 32)))
	copy(data[96:128], big.NewInt(1000000000000).FillBytes(make([]byte, 32)))
	copy(data[128:160], int256ToBytes(big.NewInt(-200000)))

	log := types.Log{
		Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		Topics: []common.Hash{
			SwapEventSig,
			common.HexToHash("0x000000000000000000000000E592427A0AEce92De3Edee1F18E0157C05861564"),
			common.HexToHash("0x000000000000000000000000Def1C0ded9bec7F1a1670819833240f027b25EfF"),
		},
		Data:        data,
		BlockNumber: 18000000,
		TxHash:      common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
		Index:       5,
	}

	// First insert should succeed
	err := sub.processLog(log)
	require.NoError(t, err)

	// Second insert should be ignored (no error)
	err = sub.processLog(log)
	require.NoError(t, err)

	// Only one event should be stored
	count, err := sub.eventRepo.CountSwapsByPool(sub.pools[0])
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestSubscriber_ProcessLog_Burn(t *testing.T) {
	sub, mockClient, _ := setupTestSubscriber(t)

	mockHeader := &types.Header{Time: 1234567892, Number: big.NewInt(18000002)}
	mockClient.On("HeaderByNumber", mock.Anything, big.NewInt(18000002)).Return(mockHeader, nil)

	// Create valid burn log
	data := make([]byte, 96)
	copy(data[0:32], big.NewInt(5000000000000).FillBytes(make([]byte, 32)))
	copy(data[32:64], big.NewInt(1000000).FillBytes(make([]byte, 32)))
	copy(data[64:96], big.NewInt(500000000000000000).FillBytes(make([]byte, 32)))

	log := types.Log{
		Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		Topics: []common.Hash{
			BurnEventSig,
			common.HexToHash("0x000000000000000000000000Def1C0ded9bec7F1a1670819833240f027b25EfF"),
			common.BigToHash(big.NewInt(-887220)),
			common.BigToHash(big.NewInt(887220)),
		},
		Data:        data,
		BlockNumber: 18000002,
		TxHash:      common.HexToHash("0xfedcba0987654321fedcba0987654321fedcba0987654321fedcba0987654321"),
		Index:       3,
	}

	err := sub.processLog(log)
	require.NoError(t, err)

	// Verify event was stored
	count, err := sub.eventRepo.CountBurnsByPool(sub.pools[0])
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestSubscriber_ProcessLog_IgnoresUnknownEvents(t *testing.T) {
	sub, _, _ := setupTestSubscriber(t)

	log := types.Log{
		Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		Topics: []common.Hash{
			common.HexToHash("0x1234567890"), // Unknown event signature
		},
		Data:        []byte{},
		BlockNumber: 18000000,
		TxHash:      common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
		Index:       5,
	}

	err := sub.processLog(log)
	require.NoError(t, err)

	// No events should be stored
	swapCount, _ := sub.eventRepo.CountSwapsByPool(sub.pools[0])
	mintCount, _ := sub.eventRepo.CountMintsByPool(sub.pools[0])
	burnCount, _ := sub.eventRepo.CountBurnsByPool(sub.pools[0])
	assert.Equal(t, 0, swapCount)
	assert.Equal(t, 0, mintCount)
	assert.Equal(t, 0, burnCount)
}

func TestSubscriber_GetStartBlock_WithCheckpoint(t *testing.T) {
	sub, _, _ := setupTestSubscriber(t)
	ctx := context.Background()

	// Save a checkpoint
	err := sub.checkpointRepo.Save(&domain.Checkpoint{
		PoolAddress: sub.pools[0],
		BlockNumber: 18000000,
		UpdatedAt:   time.Now(),
	})
	require.NoError(t, err)

	// Mock client not needed - GetStartBlock returns checkpoint + 1
	startBlock, err := sub.GetStartBlock(ctx, 17000000)
	require.NoError(t, err)
	assert.Equal(t, uint64(18000001), startBlock)
}

func TestBuildFilterQuery(t *testing.T) {
	pools := []common.Address{
		common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640"),
	}

	query := BuildFilterQuery(pools, big.NewInt(18000000), big.NewInt(18002000))

	assert.Equal(t, big.NewInt(18000000), query.FromBlock)
	assert.Equal(t, big.NewInt(18002000), query.ToBlock)
	assert.Len(t, query.Addresses, 2)
	assert.Len(t, query.Topics, 1)
	assert.Len(t, query.Topics[0], 3) // Swap, Mint, and Burn signatures
}

func TestIsDuplicateError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "UNIQUE constraint failed",
			err:      fmt.Errorf("UNIQUE constraint failed: swap_events.tx_hash, swap_events.log_index"),
			expected: true,
		},
		{
			name:     "other error",
			err:      fmt.Errorf("connection refused"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, isDuplicateError(tt.err))
		})
	}
}
