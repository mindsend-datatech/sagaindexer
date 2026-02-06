# gRPC vs JSON Performance Benchmark

## Executive Summary

This benchmark compares Protocol Buffers (gRPC) against JSON for the SagaIndexer analytics service, demonstrating significant performance advantages in serialization and payload size.

## Test Environment

- **CPU:** AMD Ryzen 7 7700X 8-Core Processor
- **OS:** Linux 6.18.7-zen1-1-zen
- **Go Version:** 1.21+
- **Test Data:** PoolStatsResponse with 11 fields (Uniswap V3 pool statistics)

## Results

### 1. Payload Size Comparison

| Format | Size (bytes) | Reduction |
|--------|-------------|-----------|
| JSON | 282 | baseline |
| Protobuf | 132 | **53% smaller** |

**Analysis:** Protocol Buffers achieves 53% payload reduction by using binary encoding and field tags instead of string keys.

### 2. Serialization Performance (Marshal)

| Format | Time (ns/op) | Speedup |
|--------|-------------|---------|
| JSON | 371.7 | baseline |
| Protobuf | 149.3 | **2.5x faster** |

### 3. Deserialization Performance (Unmarshal)

| Format | Time (ns/op) | Speedup |
|--------|-------------|---------|
| JSON | 1,651 | baseline |
| Protobuf | 216.2 | **7.6x faster** |

**Analysis:** The most dramatic improvement is in deserialization, where Protobuf is 7.6x faster than JSON. This is critical for high-throughput services processing many incoming requests.

### 4. Memory Allocation

| Operation | JSON (allocs/op) | Protobuf (allocs/op) | Reduction |
|-----------|-----------------|---------------------|-----------|
| Marshal | 2 | 1 | 50% |
| Unmarshal | 11 | 6 | 45% |

## Raw Benchmark Output

```
BenchmarkPayloadSize_Protobuf-16       8107995    150.1 ns/op   132.0 bytes   144 B/op    1 allocs/op
BenchmarkPayloadSize_JSON-16           3720728    318.2 ns/op   282.0 bytes   288 B/op    1 allocs/op
BenchmarkSerialization_Protobuf/Marshal-16     8200149    149.3 ns/op   144 B/op    1 allocs/op
BenchmarkSerialization_Protobuf/Unmarshal-16   5357528    216.2 ns/op   296 B/op    6 allocs/op
BenchmarkSerialization_JSON/Marshal-16         3200654    371.7 ns/op   432 B/op    2 allocs/op
BenchmarkSerialization_JSON/Unmarshal-16        660752   1651   ns/op   488 B/op   11 allocs/op
```

## Performance Gains Summary

| Metric | gRPC/Protobuf Advantage |
|--------|------------------------|
| Payload Size | **53% smaller** |
| Serialization | **2.5x faster** |
| Deserialization | **7.6x faster** |
| Memory Allocations | **45-50% fewer** |

## Implications for DeFi Monitoring

For a high-frequency DeFi monitoring system processing thousands of events per second:

1. **Bandwidth Savings:** 53% reduction in payload size translates to significant network cost savings, especially when streaming blockchain events
2. **Latency Reduction:** 7.6x faster deserialization means lower end-to-end latency for real-time TWAP calculations
3. **Resource Efficiency:** Fewer memory allocations reduce GC pressure, improving service stability under load

## Methodology

Benchmarks were conducted using Go's built-in testing framework with:
- Identical data structures (PoolStatsResponse)
- Same field values for fair comparison
- Multiple iterations (N > 600,000) for statistical significance
- Memory allocation tracking (-benchmem)

## Running the Benchmark

```bash
go test -bench=. -benchmem ./benchmark/...
```

## References

- [Google Protocol Buffers](https://developers.google.com/protocol-buffers)
- [gRPC Performance Best Practices](https://grpc.io/docs/guides/performance/)
- [JSON vs Protocol Buffers](https://auth0.com/blog/beating-json-performance-with-protobuf/)

---

*Generated for USP/Esalq MBA Thesis - SagaIndexer Project*
