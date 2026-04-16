package subscriber

import (
	"context"
	"fmt"
	"math/big"
	"time"

	eth "github.com/ethereum/go-ethereum" // Aliased for FilterQuery and Subscription
	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types" // Aliased for types.Log, types.Block, types.Header
	"github.com/ethereum/go-ethereum/ethclient"
)

// EthClient defines the interface for an Ethereum client.
type EthClient interface {
	Close()
	BlockNumber(ctx context.Context) (uint64, error)
	FilterLogs(ctx context.Context, query eth.FilterQuery) ([]ethtypes.Log, error)
	SubscribeFilterLogs(ctx context.Context, query eth.FilterQuery, ch chan<- ethtypes.Log) (eth.Subscription, error)
	BlockByNumber(ctx context.Context, number *big.Int) (*ethtypes.Block, error)
	HeaderByNumber(ctx context.Context, number *big.Int) (*ethtypes.Header, error)
}

// retryConfig defines the policy for RPC retries.
type retryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
}

var defaultRetryConfig = retryConfig{
	MaxRetries: 5,
	BaseDelay:  1 * time.Second,
}

// ethClient wraps an ethclient.Client with retry and concurrency control.
type ethClient struct {
	client *ethclient.Client
	sem    chan struct{}
}

// NewEthClient creates a new Ethereum client from an RPC URL with a concurrency limit.
func NewEthClient(rpcURL string) (EthClient, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("dial ethereum client: %w", err)
	}
	// Limit to 2 concurrent requests to avoid bursting external RPC providers like Infura
	return &ethClient{
		client: client,
		sem:    make(chan struct{}, 2),
	}, nil
}

// Close closes the underlying connection.
func (c *ethClient) Close() {
	c.client.Close()
}

// BlockNumber returns the current block number with retry logic.
func (c *ethClient) BlockNumber(ctx context.Context) (uint64, error) {
	var num uint64
	var err error

	err = c.withRetry(ctx, func() error {
		num, err = c.client.BlockNumber(ctx)
		return err
	})

	return num, err
}

// FilterLogs fetches logs matching the given filter query with retry logic.
func (c *ethClient) FilterLogs(ctx context.Context, query eth.FilterQuery) ([]ethtypes.Log, error) {
	var logs []ethtypes.Log
	var err error

	err = c.withRetry(ctx, func() error {
		logs, err = c.client.FilterLogs(ctx, query)
		return err
	})

	return logs, err
}

// SubscribeFilterLogs subscribes to logs matching the filter query.
func (c *ethClient) SubscribeFilterLogs(ctx context.Context, query eth.FilterQuery, ch chan<- ethtypes.Log) (eth.Subscription, error) {
	return c.client.SubscribeFilterLogs(ctx, query, ch)
}

// HeaderByNumber fetches a block header by its number with retry logic.
func (c *ethClient) HeaderByNumber(ctx context.Context, number *big.Int) (*ethtypes.Header, error) {
	var header *ethtypes.Header
	var err error

	err = c.withRetry(ctx, func() error {
		header, err = c.client.HeaderByNumber(ctx, number)
		return err
	})

	return header, err
}

// BlockByNumber fetches a block by its number with retry logic.
func (c *ethClient) BlockByNumber(ctx context.Context, number *big.Int) (*ethtypes.Block, error) {
	var block *ethtypes.Block
	var err error

	err = c.withRetry(ctx, func() error {
		block, err = c.client.BlockByNumber(ctx, number)
		return err
	})

	return block, err
}

func (c *ethClient) withRetry(ctx context.Context, fn func() error) error {
	// Acquire semaphore to limit concurrency
	select {
	case c.sem <- struct{}{}:
		defer func() { <-c.sem }()
	case <-ctx.Done():
		return ctx.Err()
	}

	config := defaultRetryConfig
	var lastErr error

	for i := 0; i <= config.MaxRetries; i++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err
		if isRateLimit(err) {
			if i == config.MaxRetries {
				break
			}
			wait := config.BaseDelay * time.Duration(1<<i)
			fmt.Printf("Rate limit hit (429), retrying in %v (attempt %d/%d)...\n", wait, i+1, config.MaxRetries)
			select {
			case <-time.After(wait):
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		// If it's not a rate limit error, return immediately
		return err
	}

	return fmt.Errorf("after %d retries: %w", config.MaxRetries, lastErr)
}

func isRateLimit(err error) bool {
	if err == nil {
		return false
	}
	// Check for common rate limit indicators in Infura/Alchemy
	msg := err.Error()
	return contains(msg, "429") || contains(msg, "Too Many Requests") || contains(msg, "-32005")
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// BuildFilterQuery creates a filter query for the given pools and event signatures.
func BuildFilterQuery(pools []common.Address, fromBlock, toBlock *big.Int) eth.FilterQuery {
	return eth.FilterQuery{
		FromBlock: fromBlock,
		ToBlock:   toBlock,
		Addresses: pools,
		Topics: [][]common.Hash{
			{SwapEventSig, MintEventSig, BurnEventSig}, // Match Swap, Mint, or Burn events
		},
	}
}
