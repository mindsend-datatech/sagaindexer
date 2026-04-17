package subscriber

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// int256ToBytes converts a big.Int to 32-byte two's complement representation
func int256ToBytes(n *big.Int) []byte {
	result := make([]byte, 32)
	if n.Sign() >= 0 {
		return n.FillBytes(result)
	}
	// Two's complement for negative: fill with 0xFF and set bytes
	for i := range result {
		result[i] = 0xff
	}
	// Get absolute value bytes and compute two's complement
	abs := new(big.Int).Abs(n)
	twos := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), abs)
	return twos.FillBytes(result)
}

// MockBlockRepository is a mock for the block repository
type MockBlockRepository struct {
	mock.Mock
}

func (m *MockBlockRepository) GetTimestamp(number uint64) (uint64, error) {
	args := m.Called(number)
	return args.Get(0).(uint64), args.Error(1)
}

func (m *MockBlockRepository) Insert(number, timestamp uint64) error {
	args := m.Called(number, timestamp)
	return args.Error(0)
}

func TestDecoder_DecodeSwap(t *testing.T) {
	mockClient := new(MockEthClient)
	mockRepo := new(MockBlockRepository)
	timestamp := uint64(1234567890)
	mockRepo.On("GetTimestamp", uint64(18000000)).Return(timestamp, nil)
	decoder := NewDecoder(mockClient, mockRepo)
	mockBlock := types.NewBlockWithHeader(&types.Header{
		Time: timestamp,
	})
	mockClient.On("BlockByNumber", mock.Anything, big.NewInt(18000000)).Return(mockBlock, nil)

	// Construct valid swap event data (5 fields * 32 bytes = 160 bytes)
	// amount0 (int256) - negative value
	// amount1 (int256) - positive value
	// sqrtPriceX96 (uint160)
	// liquidity (uint128)
	// tick (int24)
	data := make([]byte, 160)

	// amount0: -1000000 (negative, two's complement)
	copy(data[0:32], int256ToBytes(big.NewInt(-1000000)))

	// amount1: 500000000000000000
	copy(data[32:64], big.NewInt(500000000000000000).FillBytes(make([]byte, 32)))

	// sqrtPriceX96: 1234567890123456789
	copy(data[64:96], big.NewInt(1234567890123456789).FillBytes(make([]byte, 32)))

	// liquidity: 1000000000000
	copy(data[96:128], big.NewInt(1000000000000).FillBytes(make([]byte, 32)))

	// tick: -200000 (negative int24, uses int256 encoding)
	copy(data[128:160], int256ToBytes(big.NewInt(-200000)))

	log := types.Log{
		Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		Topics: []common.Hash{
			SwapEventSig,
			common.HexToHash("0x000000000000000000000000E592427A0AEce92De3Edee1F18E0157C05861564"), // sender
			common.HexToHash("0x000000000000000000000000Def1C0ded9bec7F1a1670819833240f027b25EfF"), // recipient
		},
		Data:        data,
		BlockNumber: 18000000,
		TxHash:      common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
		Index:       5,
	}

	event, err := decoder.DecodeSwap(log)
	require.NoError(t, err)

	assert.Equal(t, common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"), event.PoolAddress)
	assert.Equal(t, common.HexToAddress("0xE592427A0AEce92De3Edee1F18E0157C05861564"), event.Sender)
	assert.Equal(t, common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"), event.Recipient)
	assert.Equal(t, uint64(18000000), event.BlockNumber)
	assert.Equal(t, uint(5), event.LogIndex)

	// Amount0 should be -1000000
	assert.Equal(t, big.NewInt(-1000000).String(), event.Amount0.String())
	// Amount1 should be 500000000000000000
	assert.Equal(t, big.NewInt(500000000000000000).String(), event.Amount1.String())
	// SqrtPriceX96 should be 1234567890123456789
	assert.Equal(t, big.NewInt(1234567890123456789).String(), event.SqrtPriceX96.String())
	// Liquidity should be 1000000000000
	assert.Equal(t, big.NewInt(1000000000000).String(), event.Liquidity.String())
	// Tick should be -200000
	assert.Equal(t, int32(-200000), event.Tick)
}

func TestDecoder_DecodeSwap_InvalidTopics(t *testing.T) {
	mockClient := new(MockEthClient)
	mockRepo := new(MockBlockRepository)
	decoder := NewDecoder(mockClient, mockRepo)

	log := types.Log{
		Topics: []common.Hash{SwapEventSig},
		Data:   []byte{},
	}

	_, err := decoder.DecodeSwap(log)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least 3 topics")
}

func TestDecoder_DecodeSwap_WrongEventSig(t *testing.T) {
	mockClient := new(MockEthClient)
	mockRepo := new(MockBlockRepository)
	decoder := NewDecoder(mockClient, mockRepo)

	log := types.Log{
		Topics: []common.Hash{
			MintEventSig, // Wrong signature
			common.HexToHash("0x000000000000000000000000E592427A0AEce92De3Edee1F18E0157C05861564"),
			common.HexToHash("0x000000000000000000000000Def1C0ded9bec7F1a1670819833240f027b25EfF"),
		},
		Data: []byte{},
	}

	_, err := decoder.DecodeSwap(log)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not a swap event")
}

func TestDecoder_DecodeMint(t *testing.T) {
	mockClient := new(MockEthClient)
	mockRepo := new(MockBlockRepository)
	timestamp := uint64(1234567891)
	mockRepo.On("GetTimestamp", uint64(18000001)).Return(timestamp, nil)
	decoder := NewDecoder(mockClient, mockRepo)
	mockBlock := types.NewBlockWithHeader(&types.Header{
		Time: timestamp,
	})
	mockClient.On("BlockByNumber", mock.Anything, big.NewInt(18000001)).Return(mockBlock, nil)

	// Construct a valid mint event
	// Non-indexed fields: sender (address), amount (uint128), amount0 (uint256), amount1 (uint256)
	data := make([]byte, 128)
	// sender address (20 bytes padded to 32)
	copy(data[12:32], common.HexToAddress("0xC36442b4a4522E871399CD717aBDD847Ab11FE88").Bytes())
	// amount (uint128)
	amountBytes := big.NewInt(5000000000000).Bytes()
	copy(data[64-len(amountBytes):64], amountBytes)
	// amount0 (uint256)
	amount0Bytes := big.NewInt(1000000).Bytes()
	copy(data[96-len(amount0Bytes):96], amount0Bytes)
	// amount1 (uint256)
	amount1Bytes := big.NewInt(500000000000000000).Bytes()
	copy(data[128-len(amount1Bytes):128], amount1Bytes)

	log := types.Log{
		Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		Topics: []common.Hash{
			MintEventSig,
			common.HexToHash("0x000000000000000000000000Def1C0ded9bec7F1a1670819833240f027b25EfF"), // owner
			common.BigToHash(big.NewInt(-887220)), // tickLower (negative)
			common.BigToHash(big.NewInt(887220)),  // tickUpper (positive)
		},
		Data:        data,
		BlockNumber: 18000001,
		TxHash:      common.HexToHash("0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890"),
		Index:       2,
	}

	event, err := decoder.DecodeMint(log)
	require.NoError(t, err)

	assert.Equal(t, common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"), event.PoolAddress)
	assert.Equal(t, common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"), event.Owner)
	assert.Equal(t, common.HexToAddress("0xC36442b4a4522E871399CD717aBDD847Ab11FE88"), event.Sender)
	assert.Equal(t, uint64(18000001), event.BlockNumber)
	assert.Equal(t, uint(2), event.LogIndex)
	assert.True(t, event.Amount.Sign() > 0)
}

func TestDecoder_DecodeMint_InvalidTopics(t *testing.T) {
	mockClient := new(MockEthClient)
	mockRepo := new(MockBlockRepository)
	decoder := NewDecoder(mockClient, mockRepo)

	log := types.Log{
		Topics: []common.Hash{MintEventSig},
		Data:   []byte{},
	}

	_, err := decoder.DecodeMint(log)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least 4 topics")
}

func TestDecoder_CanDecode(t *testing.T) {
	mockClient := new(MockEthClient)
	mockRepo := new(MockBlockRepository)
	decoder := NewDecoder(mockClient, mockRepo)

	tests := []struct {
		name     string
		topics   []common.Hash
		expected bool
	}{
		{
			name:     "swap event",
			topics:   []common.Hash{SwapEventSig},
			expected: true,
		},
		{
			name:     "mint event",
			topics:   []common.Hash{MintEventSig},
			expected: true,
		},
		{
			name:     "unknown event",
			topics:   []common.Hash{common.HexToHash("0x1234")},
			expected: false,
		},
		{
			name:     "no topics",
			topics:   []common.Hash{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := types.Log{Topics: tt.topics}
			assert.Equal(t, tt.expected, decoder.CanDecode(log))
		})
	}
}

func TestIsSwapEvent(t *testing.T) {
	assert.True(t, IsSwapEvent(SwapEventSig))
	assert.False(t, IsSwapEvent(MintEventSig))
	assert.False(t, IsSwapEvent(common.Hash{}))
}

func TestIsMintEvent(t *testing.T) {
	assert.True(t, IsMintEvent(MintEventSig))
	assert.False(t, IsMintEvent(SwapEventSig))
	assert.False(t, IsMintEvent(common.Hash{}))
}

func TestIsBurnEvent(t *testing.T) {
	assert.True(t, IsBurnEvent(BurnEventSig))
	assert.False(t, IsBurnEvent(SwapEventSig))
	assert.False(t, IsBurnEvent(MintEventSig))
	assert.False(t, IsBurnEvent(common.Hash{}))
}

func TestDecoder_DecodeBurn(t *testing.T) {
	mockClient := new(MockEthClient)
	mockRepo := new(MockBlockRepository)
	timestamp := uint64(1234567892)
	mockRepo.On("GetTimestamp", uint64(18000002)).Return(timestamp, nil)
	decoder := NewDecoder(mockClient, mockRepo)
	mockBlock := types.NewBlockWithHeader(&types.Header{
		Time: timestamp,
	})
	mockClient.On("BlockByNumber", mock.Anything, big.NewInt(18000002)).Return(mockBlock, nil)

	// Construct a valid burn event
	// Non-indexed fields: amount (uint128), amount0 (uint256), amount1 (uint256)
	data := make([]byte, 96)
	// amount (uint128)
	amountBytes := big.NewInt(5000000000000).Bytes()
	copy(data[32-len(amountBytes):32], amountBytes)
	// amount0 (uint256)
	amount0Bytes := big.NewInt(1000000).Bytes()
	copy(data[64-len(amount0Bytes):64], amount0Bytes)
	// amount1 (uint256)
	amount1Bytes := big.NewInt(500000000000000000).Bytes()
	copy(data[96-len(amount1Bytes):96], amount1Bytes)

	log := types.Log{
		Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		Topics: []common.Hash{
			BurnEventSig,
			common.HexToHash("0x000000000000000000000000Def1C0ded9bec7F1a1670819833240f027b25EfF"), // owner
			common.BigToHash(big.NewInt(-887220)), // tickLower (negative)
			common.BigToHash(big.NewInt(887220)),  // tickUpper (positive)
		},
		Data:        data,
		BlockNumber: 18000002,
		TxHash:      common.HexToHash("0xfedcba0987654321fedcba0987654321fedcba0987654321fedcba0987654321"),
		Index:       3,
	}

	event, err := decoder.DecodeBurn(log)
	require.NoError(t, err)

	assert.Equal(t, common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"), event.PoolAddress)
	assert.Equal(t, common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"), event.Owner)
	assert.Equal(t, uint64(18000002), event.BlockNumber)
	assert.Equal(t, uint(3), event.LogIndex)
	assert.Equal(t, big.NewInt(5000000000000).String(), event.Amount.String())
	assert.Equal(t, big.NewInt(1000000).String(), event.Amount0.String())
	assert.Equal(t, big.NewInt(500000000000000000).String(), event.Amount1.String())
}

func TestDecoder_DecodeBurn_InvalidTopics(t *testing.T) {
	mockClient := new(MockEthClient)
	mockRepo := new(MockBlockRepository)
	decoder := NewDecoder(mockClient, mockRepo)

	log := types.Log{
		Topics: []common.Hash{BurnEventSig},
		Data:   []byte{},
	}

	_, err := decoder.DecodeBurn(log)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least 4 topics")
}

func TestDecoder_DecodeBurn_WrongEventSig(t *testing.T) {
	mockClient := new(MockEthClient)
	mockRepo := new(MockBlockRepository)
	decoder := NewDecoder(mockClient, mockRepo)

	log := types.Log{
		Topics: []common.Hash{
			SwapEventSig, // Wrong signature
			common.HexToHash("0x000000000000000000000000Def1C0ded9bec7F1a1670819833240f027b25EfF"),
			common.BigToHash(big.NewInt(-887220)),
			common.BigToHash(big.NewInt(887220)),
		},
		Data: []byte{},
	}

	_, err := decoder.DecodeBurn(log)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not a burn event")
}

func TestDecoder_CanDecode_WithBurn(t *testing.T) {
	mockClient := new(MockEthClient)
	mockRepo := new(MockBlockRepository)
	decoder := NewDecoder(mockClient, mockRepo)

	log := types.Log{Topics: []common.Hash{BurnEventSig}}
	assert.True(t, decoder.CanDecode(log))
}
