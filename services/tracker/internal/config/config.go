package config

import (
	"fmt"
	"os"

	"sagaindexer/services/tracker/internal/domain"
)

// Config holds the tracker service configuration.
type Config struct {
	RPCURL     string
	DBPath     string
	Pools      []domain.Pool
	StartBlock uint64
	GRPCPort   string
	TLSCert    string
	TLSKey     string
	TLSCA      string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	rpcURL := os.Getenv("RPC_URL")
	if rpcURL == "" {
		return nil, fmt.Errorf("RPC_URL environment variable is required")
	}

	poolAddrs := os.Getenv("POOL_ADDRESSES")
	pools, err := domain.ParsePoolAddresses(poolAddrs)
	if err != nil {
		return nil, fmt.Errorf("parse POOL_ADDRESSES: %w", err)
	}

	if len(pools) == 0 {
		return nil, fmt.Errorf("POOL_ADDRESSES environment variable is required")
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./tracker.db"
	}

	var startBlock uint64
	if s := os.Getenv("START_BLOCK"); s != "" {
		if _, err := fmt.Sscanf(s, "%d", &startBlock); err != nil {
			return nil, fmt.Errorf("invalid START_BLOCK: %w", err)
		}
	}

	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "50051"
	}

	return &Config{
		RPCURL:     rpcURL,
		DBPath:     dbPath,
		Pools:      pools,
		StartBlock: startBlock,
		GRPCPort:   grpcPort,
		TLSCert:    os.Getenv("TLS_CERT"),
		TLSKey:     os.Getenv("TLS_KEY"),
		TLSCA:      os.Getenv("TLS_CA"),
	}, nil
}
