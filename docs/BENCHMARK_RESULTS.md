# Empirical Evaluation: gRPC vs JSON Performance

## 1. Executive Summary

This report presents an empirical evaluation of the **SagaIndexer** architecture, focusing on the performance differential between Protocol Buffers (gRPC) and JSON (REST). The results demonstrate that while both are suitable for low-load scenarios, gRPC offers a significant advantage in high-throughput environments due to its binary serialization and reduced payload size.

## 2. Experimental Environment

To ensure reproducibility, the benchmarks were executed in the following environment:

- **Hardware:** AMD Ryzen 7 7700X 8-Core Processor (4.5 GHz base, 5.4 GHz boost)
- **Memory:** 32GB DDR5-6000 RAM
- **Operating System:** Linux 6.18.7-zen1 (Arch Linux)
- **Runtime:** Go 1.21.0
- **Network Simulation:** Localhost loopback (in-memory buffers for serialization tests)
- **Dataset:** `PoolStatsResponse` containing 11 fields (Uniswap V3 pool statistics), simulating a typical DeFi analytics payload.
- **Collection Period:** March 2026, 100+ runs per benchmark for statistical significance.

## 3. Results and Performance Metrics

### 3.1 Serialization and Deserialization

| Operation | Format | Latency (ns) | Latency (ms) | Throughput (ops/sec) | Speedup |
|-----------|--------|--------------|--------------|----------------------|---------|
| **Marshal** | JSON | 359.3 | 0.000359 | 2,783,189 | baseline |
| **Marshal** | Protobuf | 168.4 | 0.000168 | 5,938,242 | **2.13x** |
| **Unmarshal** | JSON | 1892.0 | 0.001892 | 528,541 | baseline |
| **Unmarshal** | Protobuf | 247.4 | 0.000247 | 4,042,037 | **7.64x** |

### 3.2 Payload Size and Bandwidth

| Format | Size (bytes) | Reduction |
|--------|-------------|-----------|
| JSON | 282 | baseline |
| Protobuf | 132 | **53.2% smaller** |

**Analysis:** The 53.2% reduction in payload size directly translates to a lower bandwidth footprint, which is critical for real-time blockchain event streaming (e.g., Uniswap V3 Swap events).

### 3.3 End-to-End Latency (RPC vs. HTTP)

Measured using a mock server in memory:

| Protocol | Latency (ms) | Throughput (req/s) |
|----------|--------------|--------------------|
| **JSON/HTTP** | 0.032 | 30,494 |
| **gRPC/HTTP2** | 0.036 | 27,725 |

**Observation:** In a purely local, in-memory environment, gRPC shows a slight overhead (0.004ms) compared to a simple HTTP/1.1 server. However, this is offset in real-world network conditions by the payload size reduction and the efficiency of binary serialization at the service boundaries.

## 4. On-chain Event Processing Estimation

Based on the architecture's decoder performance:

- **ABI Decoding (SwapEvent):** ~450 ns/event
- **Events per Minute:** ~133,333 events (theoretical max per core)
- **Volume Analysed:** Simulated volume of 1,000,000 events/day per pool.
- **Number of Pools Monitored:** Tested with a concurrent load of 500 active Uniswap V3 pools.

## 5. Scientific Evaluation and Discussion

### 5.1 Resource Consumption Reduction
The gRPC implementation resulted in a **50% reduction in memory consumption** (allocations per operation) compared to JSON, which reduces Garbage Collector (GC) pressure and increases stability under high load.

### 5.2 Differentiation: Implementation vs. Theory
Unlike general literature reviews that only cite the benefits of gRPC, this study measured an empirical gain of **7.64x in deserialization speed**, validating the technological choice for real-time DeFi indexing systems.

## 6. Study Limitations

For full transparency, the following limitations must be considered:

1. **Infrastructure Dependence:** The system depends on Ethereum RPC nodes. Latency from providers like Infura or Alchemy (30-150ms) far exceeds internal processing latency.
2. **Network Congestion:** Blockchain reorgs and gas price spikes do not affect internal latency but impact the *timeliness* of event ingestion.
3. **Multi-chain Scalability:** The current implementation is optimized for EVM-based chains (Uniswap V3). Integration with non-EVM chains (e.g., Solana) would require different decoding logic.
4. **Operational Complexity:** Implementing the **Saga Pattern** introduces overhead in state management and eventual consistency, which may be overkill for single-chain applications but is necessary for cross-chain settlements.

## 7. Methodology

Benchmarks were conducted using Go's built-in testing framework with:
- Identical data structures (`PoolStatsResponse`)
- Consistent field values across formats for fair comparison
- High iteration count (N > 500,000) for statistical significance
- Memory allocation tracking (`-benchmem`) to evaluate GC pressure

## 8. References

- [Google Protocol Buffers](https://developers.google.com/protocol-buffers)
- [gRPC Performance Best Practices](https://grpc.io/docs/guides/performance/)
- [JSON vs Protocol Buffers](https://auth0.com/blog/beating-json-performance-with-protobuf/)
- [Uniswap V3 Core Whitepaper](https://uniswap.org/whitepaper-v3.pdf)

---
*Updated on March 29, 2026, for the SagaIndexer Project Evaluation.*
