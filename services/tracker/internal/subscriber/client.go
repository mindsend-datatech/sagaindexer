package subscriber

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// EthClient defines the interface for an Ethereum client.
type EthClient interface {
	Close()
	BlockNumber(ctx context.Context) (uint64, error)
	FilterLogs(ctx context.Context, query ethereum.FilterQuery) ([]types.Log, error)
	SubscribeFilterLogs(ctx context.Context, query ethereum.FilterQuery, ch chan<- types.Log) (ethereum.Subscription, error)
}

// ethClient wraps an ethclient.Client.
type ethClient struct {
	client *ethclient.Client
}

// NewEthClient creates a new Ethereum client from an RPC URL.
func NewEthClient(rpcURL string) (EthClient, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("dial ethereum client: %w", err)
	}
	return &ethClient{client: client}, nil
}

// Close closes the underlying connection.
func (c *ethClient) Close() {
	c.client.Close()
}

// BlockNumber returns the current block number.
func (c *ethClient) BlockNumber(ctx context.Context) (uint64, error) {
	return c.client.BlockNumber(ctx)
}

// FilterLogs fetches logs matching the given filter query.
func (c *ethClient) FilterLogs(ctx context.Context, query ethereum.FilterQuery) ([]types.Log, error) {
	return c.client.FilterLogs(ctx, query)
}

// SubscribeFilterLogs subscribes to logs matching the filter query.
func (c *ethClient) SubscribeFilterLogs(ctx context.Context, query ethereum.FilterQuery, ch chan<- types.Log) (ethereum.Subscription, error) {
	return c.client.SubscribeFilterLogs(ctx, query, ch)
}

// BuildFilterQuery creates a filter query for the given pools and event signatures.
func BuildFilterQuery(pools []common.Address, fromBlock, toBlock *big.Int) ethereum.FilterQuery {
	return ethereum.FilterQuery{
		FromBlock: fromBlock,
		ToBlock:   toBlock,
		Addresses: pools,
		Topics: [][]common.Hash{
			{SwapEventSig, MintEventSig, BurnEventSig}, // Match Swap, Mint, or Burn events
		},
	}
}
