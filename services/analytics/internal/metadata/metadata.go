package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/redis/go-redis/v9"
)

var (
	erc20ABI abi.ABI
	poolABI  abi.ABI
)

func init() {
	var err error
	erc20ABI, err = abi.JSON(strings.NewReader(`[
		{"constant":true,"inputs":[],"name":"symbol","outputs":[{"name":"","type":"string"}],"payable":false,"stateMutability":"view","type":"function"},
		{"constant":true,"inputs":[],"name":"decimals","outputs":[{"name":"","type":"uint8"}],"payable":false,"stateMutability":"view","type":"function"}
	]`))
	if err != nil {
		panic(err)
	}

	poolABI, err = abi.JSON(strings.NewReader(`[
		{"constant":true,"inputs":[],"name":"token0","outputs":[{"name":"","type":"address"}],"payable":false,"stateMutability":"view","type":"function"},
		{"constant":true,"inputs":[],"name":"token1","outputs":[{"name":"","type":"address"}],"payable":false,"stateMutability":"view","type":"function"}
	]`))
	if err != nil {
		panic(err)
	}
}

type TokenInfo struct {
	Address  common.Address
	Symbol   string
	Decimals uint8
}

type PoolMetadata struct {
	Address common.Address
	Token0  TokenInfo
	Token1  TokenInfo
	Name    string
}

type Client struct {
	ethClient *ethclient.Client
	redis     *redis.Client
	cache     map[common.Address]*PoolMetadata
	mu        sync.RWMutex
}

func NewClient(rpcURL string, redisURL string) (*Client, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, err
	}

	var rdb *redis.Client
	if redisURL != "" {
		rdb = redis.NewClient(&redis.Options{
			Addr: redisURL,
		})
	}

	return &Client{
		ethClient: client,
		redis:     rdb,
		cache:     make(map[common.Address]*PoolMetadata),
	}, nil
}

func (c *Client) GetPoolMetadata(ctx context.Context, poolAddr common.Address) (*PoolMetadata, error) {
	// 1. Check RAM Cache
	c.mu.RLock()
	if meta, ok := c.cache[poolAddr]; ok {
		c.mu.RUnlock()
		return meta, nil
	}
	c.mu.RUnlock()

	// 2. Check Redis Cache
	if c.redis != nil {
		key := fmt.Sprintf("metadata:pool:%s", poolAddr.Hex())
		data, err := c.redis.Get(ctx, key).Result()
		if err == nil {
			var meta PoolMetadata
			if err := json.Unmarshal([]byte(data), &meta); err == nil {
				c.mu.Lock()
				c.cache[poolAddr] = &meta
				c.mu.Unlock()
				return &meta, nil
			}
		}
	}

	// Fetch token addresses from pool
	t0Addr, err := c.callAddress(ctx, poolAddr, "token0")
	if err != nil {
		return nil, fmt.Errorf("token0: %w", err)
	}
	t1Addr, err := c.callAddress(ctx, poolAddr, "token1")
	if err != nil {
		return nil, fmt.Errorf("token1: %w", err)
	}

	// Fetch token metadata
	t0Info, err := c.getTokenInfo(ctx, t0Addr)
	if err != nil {
		return nil, fmt.Errorf("token0 info: %w", err)
	}
	t1Info, err := c.getTokenInfo(ctx, t1Addr)
	if err != nil {
		return nil, fmt.Errorf("token1 info: %w", err)
	}

	meta := &PoolMetadata{
		Address: poolAddr,
		Token0:  *t0Info,
		Token1:  *t1Info,
		Name:    fmt.Sprintf("%s/%s", t0Info.Symbol, t1Info.Symbol),
	}

	c.mu.Lock()
	c.cache[poolAddr] = meta
	c.mu.Unlock()

	// 4. Save to Redis (Persistent)
	if c.redis != nil {
		key := fmt.Sprintf("metadata:pool:%s", poolAddr.Hex())
		data, _ := json.Marshal(meta)
		c.redis.Set(ctx, key, data, 30*24*time.Hour) // Cache for 30 days
	}

	return meta, nil
}

func (c *Client) getTokenInfo(ctx context.Context, addr common.Address) (*TokenInfo, error) {
	symbol, err := c.callString(ctx, addr, "symbol")
	if err != nil {
		symbol = addr.Hex()[:6] // Fallback
	}
	decimals, err := c.callUint8(ctx, addr, "decimals")
	if err != nil {
		decimals = 18 // Fallback
	}

	return &TokenInfo{
		Address:  addr,
		Symbol:   symbol,
		Decimals: decimals,
	}, nil
}

func (c *Client) callAddress(ctx context.Context, target common.Address, method string) (common.Address, error) {
	data, err := poolABI.Pack(method)
	if err != nil {
		return common.Address{}, err
	}

	msg := ethereum.CallMsg{To: &target, Data: data}
	out, err := c.ethClient.CallContract(ctx, msg, nil)
	if err != nil {
		return common.Address{}, err
	}

	var res common.Address
	err = poolABI.UnpackIntoInterface(&res, method, out)
	return res, err
}

func (c *Client) callString(ctx context.Context, target common.Address, method string) (string, error) {
	data, err := erc20ABI.Pack(method)
	if err != nil {
		return "", err
	}

	msg := ethereum.CallMsg{To: &target, Data: data}
	out, err := c.ethClient.CallContract(ctx, msg, nil)
	if err != nil {
		return "", err
	}

	var res string
	err = erc20ABI.UnpackIntoInterface(&res, method, out)
	return res, err
}

func (c *Client) callUint8(ctx context.Context, target common.Address, method string) (uint8, error) {
	data, err := erc20ABI.Pack(method)
	if err != nil {
		return 0, err
	}

	msg := ethereum.CallMsg{To: &target, Data: data}
	out, err := c.ethClient.CallContract(ctx, msg, nil)
	if err != nil {
		return 0, err
	}

	var res uint8
	err = erc20ABI.UnpackIntoInterface(&res, method, out)
	return res, err
}

// ScaleValue scales a raw big.Int by decimals into a float64.
func ScaleValue(val *big.Int, decimals uint8) float64 {
	f := new(big.Float).SetInt(val)
	div := new(big.Float).SetFloat64(1.0)
	for i := 0; i < int(decimals); i++ {
		div.Mul(div, big.NewFloat(10))
	}
	res, _ := f.Quo(f, div).Float64()
	return res
}
