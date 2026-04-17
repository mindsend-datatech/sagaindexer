package subscriber

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/mock"
)

type mockEthClientForBench struct {
	mock.Mock
}

func (m *mockEthClientForBench) BlockByNumber(ctx context.Context, number *big.Int) (*ethtypes.Block, error) {
	args := m.Called(ctx, number)
	// Simulate RPC latency
	time.Sleep(10 * time.Millisecond)
	return args.Get(0).(*ethtypes.Block), args.Error(1)
}

func (m *mockEthClientForBench) FilterLogs(ctx context.Context, q ethereum.FilterQuery) ([]ethtypes.Log, error) {
	args := m.Called(ctx, q)
	return args.Get(0).([]ethtypes.Log), args.Error(1)
}

func (m *mockEthClientForBench) HeaderByNumber(ctx context.Context, number *big.Int) (*ethtypes.Header, error) {
	args := m.Called(ctx, number)
	return args.Get(0).(*ethtypes.Header), args.Error(1)
}

func (m *mockEthClientForBench) BlockNumber(ctx context.Context) (uint64, error) {
	args := m.Called(ctx)
	return args.Get(0).(uint64), args.Error(1)
}

func (m *mockEthClientForBench) SubscribeFilterLogs(ctx context.Context, q ethereum.FilterQuery, ch chan<- ethtypes.Log) (ethereum.Subscription, error) {
	args := m.Called(ctx, q, ch)
	return args.Get(0).(ethereum.Subscription), args.Error(1)
}

func (m *mockEthClientForBench) Close() {}

type mockBlockRepoForBench struct {
	mock.Mock
}

func (m *mockBlockRepoForBench) GetTimestamp(number uint64) (uint64, error) {
	return 123456789, nil
}

func (m *mockBlockRepoForBench) Insert(number, timestamp uint64) error {
	return nil
}

func BenchmarkDecoder_CacheImpact(b *testing.B) {
	client := new(mockEthClientForBench)
	repo := new(mockBlockRepoForBench)
	
	// Pre-create a block to return
	header := &ethtypes.Header{
		Time:   123456789,
		Number: big.NewInt(18000000),
	}
	block := ethtypes.NewBlockWithHeader(header)
	
	client.On("BlockByNumber", mock.Anything, mock.Anything).Return(block, nil)

	decoder := NewDecoder(client, repo)

	// Sample log
	log := ethtypes.Log{
		BlockNumber: 18000000,
		Address:     common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		Topics: []common.Hash{
			SwapEventSig,
			common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000001"),
			common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000002"),
		},
		Data: make([]byte, 160), // Dummy data for unpacking
	}

	b.Run("Cache-Miss (Always new decoder)", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			d := NewDecoder(client, repo)
			_, _ = d.DecodeSwap(log)
		}
	})

	b.Run("Cache-Hit (Reusing decoder)", func(b *testing.B) {
		// Fill cache first
		_, _ = decoder.DecodeSwap(log)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = decoder.DecodeSwap(log)
		}
	})
}
