# Architecture Documentation

## System Design Principles

### Domain-Driven Design (DDD)
Each service owns its domain and data:
- **Tracker**: Owns blockchain events (Swap, Mint, Burn)
- **Analytics**: Owns computed metrics (TWAP, liquidity distribution)
- **Auth**: Owns user identity and sessions

### Microservices Communication

```
┌─────────────────────────────────────────────────────────────────┐
│                         Communication Matrix                     │
├───────────────┬────────────┬────────────┬────────────┬──────────┤
│               │  Tracker   │ Analytics  │    Auth    │  Gateway │
├───────────────┼────────────┼────────────┼────────────┼──────────┤
│ Tracker       │     -      │   gRPC     │     -      │   HTTP   │
│ Analytics     │   gRPC     │     -      │     -      │   HTTP   │
│ Auth          │     -      │     -      │     -      │   HTTP   │
│ Gateway       │   HTTP     │   HTTP     │   HTTP     │    -     │
│ External      │     -      │     -      │     -      │   HTTPS  │
└───────────────┴────────────┴────────────┴────────────┴──────────┘
```

## Service Details

### Tracker Service

**Purpose:** Index Uniswap V3 events from Ethereum blockchain

**Event Flow:**
```
Ethereum Node ─────► go-ethereum ─────► Decoder ─────► Repository ─────► SQLite
                     (FilterLogs)       (ABI)          (Insert)
```

**Key Components:**
- `subscriber/`: Ethereum log subscription and backfill
- `decoder/`: ABI decoding for Swap, Mint, Burn events
- `repository/`: SQLite persistence with WAL mode
- `grpc/`: Event query API

**Checkpoint Strategy:**
- Saves progress every 12 blocks
- Enables resume from last checkpoint on restart
- Prevents duplicate event processing

### Analytics Service

**Purpose:** Compute DeFi metrics from indexed events

**Calculation Flow:**
```
Tracker (gRPC) ─────► Calculator ─────► Response
                      │
                      ├── TWAP: Σ(price × time) / Σ(time)
                      ├── Liquidity: Aggregate by tick range
                      └── Stats: Count + Volume aggregation
```

**Key Components:**
- `calculator/twap.go`: Time-weighted average price
- `calculator/liquidity.go`: Tick-range liquidity distribution
- `calculator/stats.go`: Volume and fee estimation

**TWAP Formula:**
```
TWAP = Σ(price_i × duration_i) / Σ(duration_i)

Where:
- price_i = 1.0001^tick (Uniswap V3 tick to price conversion)
- duration_i = timestamp_{i+1} - timestamp_i
```

### Auth Service

**Purpose:** User authentication and session management

**Token Flow:**
```
Register ─────► Hash Password ─────► Store User
                (bcrypt)

Login ─────► Verify Password ─────► Generate JWT ─────► Create Session
             (bcrypt)               (HS256)

Request ─────► Validate JWT ─────► Extract Claims ─────► Authorize
               (Gateway)
```

**JWT Claims:**
```json
{
  "sub": "user-uuid",
  "email": "user@example.com",
  "exp": 1234567890,
  "iat": 1234567890
}
```

### Saga Orchestrator

**Purpose:** Manage distributed transactions with fault tolerance

**Saga Execution Flow:**
```
Start ─────► Step 1 ─────► Step 2 ─────► Step 3 ─────► Complete
              │              │              │
              ▼              ▼              ▼
          (success)      (success)      (failure)
                                            │
                                            ▼
                         ◄─────────── Compensate Step 2
                         ◄─────────── Compensate Step 1
                                            │
                                            ▼
                                       Compensated
```

**Circuit Breaker States:**
```
         success                 timeout
    ┌──────────────┐        ┌──────────────┐
    │              │        │              │
    ▼              │        ▼              │
┌────────┐    ┌────────┐    ┌──────────┐   │
│ CLOSED │───►│  OPEN  │───►│HALF-OPEN │───┘
└────────┘    └────────┘    └──────────┘
    ▲         (failures      (timeout)    │
    │          >= threshold)              │
    └─────────────────────────────────────┘
                  success
```

## API Gateway (KrakenD)

**Purpose:** Single entry point with security and routing

**Request Flow:**
```
Client ─────► KrakenD ─────► JWT Validation ─────► Rate Limit ─────► Backend
                                  │                    │
                                  ▼                    ▼
                             (Reject if           (Reject if
                              invalid)             exceeded)
```

**Rate Limits:**
| Endpoint | Max Rate | Client Rate | Strategy |
|----------|----------|-------------|----------|
| `/auth/register` | 10/s | 5/s | IP |
| `/auth/login` | 20/s | 5/s | IP |
| `/pools/*/twap` | 100/s | 20/s | IP |
| `/pools/*/stats` | 100/s | 20/s | IP |

## Data Models

### Tracker Domain

```go
// SwapEvent represents a Uniswap V3 swap
type SwapEvent struct {
    PoolAddress  common.Address
    BlockNumber  uint64
    TxHash       common.Hash
    LogIndex     uint
    Sender       common.Address
    Recipient    common.Address
    Amount0      *big.Int  // Negative = out, Positive = in
    Amount1      *big.Int
    SqrtPriceX96 *big.Int  // sqrt(price) * 2^96
    Liquidity    *big.Int
    Tick         int32     // Current tick after swap
}

// MintEvent represents liquidity addition
type MintEvent struct {
    PoolAddress common.Address
    BlockNumber uint64
    TxHash      common.Hash
    LogIndex    uint
    Sender      common.Address
    Owner       common.Address
    TickLower   int32
    TickUpper   int32
    Amount      *big.Int  // Liquidity amount
    Amount0     *big.Int
    Amount1     *big.Int
}

// BurnEvent represents liquidity removal
type BurnEvent struct {
    PoolAddress common.Address
    BlockNumber uint64
    TxHash      common.Hash
    LogIndex    uint
    Owner       common.Address
    TickLower   int32
    TickUpper   int32
    Amount      *big.Int
    Amount0     *big.Int
    Amount1     *big.Int
}
```

### Database Schema (SQLite)

```sql
-- Swap events table
CREATE TABLE swap_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    pool_address TEXT NOT NULL,
    block_number INTEGER NOT NULL,
    tx_hash TEXT NOT NULL,
    log_index INTEGER NOT NULL,
    sender TEXT NOT NULL,
    recipient TEXT NOT NULL,
    amount0 TEXT NOT NULL,
    amount1 TEXT NOT NULL,
    sqrt_price_x96 TEXT NOT NULL,
    liquidity TEXT NOT NULL,
    tick INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tx_hash, log_index)
);

-- Checkpoints table
CREATE TABLE checkpoints (
    pool_address TEXT PRIMARY KEY,
    block_number INTEGER NOT NULL,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for efficient queries
CREATE INDEX idx_swap_pool_block ON swap_events(pool_address, block_number);
CREATE INDEX idx_mint_pool_block ON mint_events(pool_address, block_number);
CREATE INDEX idx_burn_pool_block ON burn_events(pool_address, block_number);
```

## Protocol Buffers

### Tracker Service (tracker.proto)
```protobuf
service TrackerService {
  rpc GetEvents(GetEventsRequest) returns (GetEventsResponse);
  rpc StreamEvents(StreamEventsRequest) returns (stream PoolEvent);
  rpc GetCheckpoints(GetCheckpointsRequest) returns (GetCheckpointsResponse);
}
```

### Analytics Service (analytics.proto)
```protobuf
service AnalyticsService {
  rpc GetTWAP(TWAPRequest) returns (TWAPResponse);
  rpc GetLiquidityDistribution(LiquidityDistributionRequest) returns (LiquidityDistributionResponse);
  rpc GetPoolStats(PoolStatsRequest) returns (PoolStatsResponse);
}
```

## Security Architecture

### Zero-Trust Model
1. **No implicit trust**: Every request is validated
2. **Least privilege**: Services only access what they need
3. **Encryption**: mTLS for internal, HTTPS for external

### mTLS Certificate Chain
```
CA (ca.crt) ─────► Gateway Certificate (gateway.crt)
             │
             ├───► Tracker Certificate (tracker.crt)
             │
             ├───► Analytics Certificate (analytics.crt)
             │
             └───► Auth Certificate (auth.crt)
```

### JWT Token Validation
```
1. Extract token from Authorization header
2. Verify signature using JWT_SECRET
3. Check expiration (exp claim)
4. Extract user ID (sub claim)
5. Proceed to backend service
```

## Resilience Patterns

### Circuit Breaker
Prevents cascade failures when a service is unhealthy.

**Configuration:**
```go
Config{
    FailureThreshold:   5,           // Open after 5 failures
    ResetTimeout:       30 * time.Second,  // Try again after 30s
    HalfOpenMaxRequest: 1,           // Allow 1 test request
}
```

### Saga Pattern
Ensures data consistency across services with compensating transactions.

**Block Processing Saga:**
1. Fetch logs from Ethereum
2. Decode events
3. Persist to database
4. Update checkpoint
5. Notify analytics

**On failure at step 3:**
1. Compensate: Log decode error
2. Compensate: Mark block as failed
3. State: Compensated

### Retry with Exponential Backoff
```go
Step{
    Name:       "fetch-logs",
    MaxRetries: 3,
    RetryDelay: 100 * time.Millisecond,  // 100ms, 200ms, 400ms
}
```

## Performance Considerations

### SQLite Optimization
- WAL mode for concurrent reads
- **Concurrency Model**: Connection pool is strictly limited to 1 (`SetMaxOpenConns(1)`) to prevent `SQLITE_BUSY` locks during massive parallel backfill operations, serializing writes while maintaining high read throughput.
- Indexed queries on (pool_address, block_number)
- Unique constraint prevents duplicates

### gRPC Benefits
- Binary protocol (smaller payload)
- HTTP/2 multiplexing
- Streaming support
- Code generation

### Caching Strategy
- Redis for TWAP results (TTL: 1 block ~12s)
- Redis for liquidity snapshots (TTL: 60s)
- Invalidation on new events

## Deployment

### Docker Compose Services
| Service | Port | Protocol | Exposed |
|---------|------|----------|---------|
| gateway | 8080 | HTTP | Yes |
| auth | 8081 | HTTP | No |
| tracker | 50051 | gRPC | No |
| tracker-http | 8083 | HTTP | No |
| analytics | 50052 | gRPC | No |
| analytics-http | 8082 | HTTP | No |
| redis | 6379 | Redis | No |

### Resource Requirements
| Service | CPU | Memory |
|---------|-----|--------|
| Tracker | 0.5 | 256MB |
| Analytics | 0.25 | 128MB |
| Auth | 0.25 | 128MB |
| Gateway | 0.25 | 128MB |
| Redis | 0.1 | 64MB |

## Monitoring

### Prometheus Metrics
All services expose `/metrics` endpoint with:
- `http_requests_total` - HTTP request count
- `http_request_duration_seconds` - Request latency histogram
- `grpc_requests_total` - gRPC request count
- `tracker_events_processed_total` - Blockchain events by type
- `tracker_blocks_indexed` - Latest indexed block per pool
- `tracker_network_tip` - Current Ethereum block tip (for Sync Lag)
- `circuit_breaker_state` - Circuit breaker states
- `saga_executions_total` - Saga execution counts
- `saga_step_duration_seconds` - Saga step latency histogram
- `database_connections` - Database connection pool status (active/idle)
- `go_goroutines` / `go_memstats_*` - Deep Go runtime metrics

### Grafana Dashboards
The provisioning automatically loads 4 specialized dashboards:
1. **SagaIndexer Dashboard**: The main entry point covering Sync Lag, gRPC/HTTP rates, and overall events.
2. **Deep System Health**: Operational metrics focusing on Goroutine leaks, Heap allocation, and Database connection pools.
3. **Saga Lifecycle**: High-resolution latency and error rate tracking for each step in distributed transactions.
4. **Uniswap V3 Pool Analytics**: DeFi-specific metrics like Impermanent Loss, Realized Volatility, and Capital Efficiency.

### Access
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (admin/sagaindexer)

## PostgreSQL Schema (Auth)

```sql
CREATE TABLE users (
    id VARCHAR(36) PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE sessions (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    refresh_token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_refresh_token ON sessions(refresh_token);
```

## Future Enhancements
- Jaeger for distributed tracing
- AlertManager for alerting rules
- Custom Grafana alerts
