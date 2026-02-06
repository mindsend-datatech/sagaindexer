package domain

import (
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

// Pool represents a Uniswap V3 liquidity pool to track.
type Pool struct {
	Address common.Address
	Name    string // Optional human-readable name (e.g., "USDC/ETH")
}

// ParsePoolAddresses parses a comma-separated list of hex addresses.
// Returns an error if any address is invalid.
func ParsePoolAddresses(csv string) ([]Pool, error) {
	if csv == "" {
		return nil, nil
	}

	parts := strings.Split(csv, ",")
	pools := make([]Pool, 0, len(parts))

	for _, part := range parts {
		addr := strings.TrimSpace(part)
		if addr == "" {
			continue
		}

		if !common.IsHexAddress(addr) {
			return nil, fmt.Errorf("invalid pool address: %s", addr)
		}

		pools = append(pools, Pool{
			Address: common.HexToAddress(addr),
		})
	}

	return pools, nil
}

// PoolAddresses extracts addresses from a slice of pools.
func PoolAddresses(pools []Pool) []common.Address {
	addrs := make([]common.Address, len(pools))
	for i, p := range pools {
		addrs[i] = p.Address
	}
	return addrs
}
