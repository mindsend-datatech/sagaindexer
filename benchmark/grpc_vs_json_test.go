package benchmark

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
)

// Sample data structures for JSON comparison
type TWAPRequestJSON struct {
	PoolAddress string `json:"pool_address"`
	TimeRange   string `json:"time_range"`
}

type TWAPResponseJSON struct {
	PoolAddress    string `json:"pool_address"`
	Twap           string `json:"twap"`
	TwapInverse    string `json:"twap_inverse"`
	StartBlock     uint64 `json:"start_block"`
	EndBlock       uint64 `json:"end_block"`
	StartTimestamp int64  `json:"start_timestamp"`
	EndTimestamp   int64  `json:"end_timestamp"`
}

type PoolStatsResponseJSON struct {
	PoolAddress string `json:"pool_address"`
	SwapCount   uint64 `json:"swap_count"`
	MintCount   uint64 `json:"mint_count"`
	BurnCount   uint64 `json:"burn_count"`
	Volume0     string `json:"volume0"`
	Volume1     string `json:"volume1"`
	Fees0       string `json:"fees0"`
	Fees1       string `json:"fees1"`
	TimeRange   string `json:"time_range"`
	FromBlock   uint64 `json:"from_block"`
	ToBlock     uint64 `json:"to_block"`
}

// Mock gRPC server for benchmarking
type mockAnalyticsServer struct {
	analyticsv1.UnimplementedAnalyticsServiceServer
}

func (s *mockAnalyticsServer) GetTWAP(ctx context.Context, req *analyticsv1.TWAPRequest) (*analyticsv1.TWAPResponse, error) {
	return &analyticsv1.TWAPResponse{
		PoolAddress:    req.PoolAddress,
		Twap:           "1850.543200",
		TwapInverse:    "0.000540",
		StartBlock:     18000000,
		EndBlock:       18000300,
		StartTimestamp: 1700000000,
		EndTimestamp:   1700003600,
	}, nil
}

func (s *mockAnalyticsServer) GetPoolStats(ctx context.Context, req *analyticsv1.PoolStatsRequest) (*analyticsv1.PoolStatsResponse, error) {
	return &analyticsv1.PoolStatsResponse{
		PoolAddress: req.PoolAddress,
		SwapCount:   15000,
		MintCount:   500,
		BurnCount:   300,
		Volume0:     "1000000000000000000000",
		Volume1:     "500000000000",
		Fees0:       "50000000000000000",
		Fees1:       "25000000",
		TimeRange:   req.TimeRange,
		FromBlock:   18000000,
		ToBlock:     18000300,
	}, nil
}

// BenchmarkGRPC_TWAP benchmarks gRPC TWAP calls
func BenchmarkGRPC_TWAP(b *testing.B) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		b.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	analyticsv1.RegisterAnalyticsServiceServer(grpcServer, &mockAnalyticsServer{})
	go grpcServer.Serve(lis)
	defer grpcServer.Stop()

	conn, err := grpc.NewClient(
		lis.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		b.Fatal(err)
	}
	defer conn.Close()

	client := analyticsv1.NewAnalyticsServiceClient(conn)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := client.GetTWAP(ctx, &analyticsv1.TWAPRequest{
			PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
			TimeRange:   analyticsv1.TimeRange_TIME_RANGE_1H,
		})
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkJSON_TWAP benchmarks JSON/HTTP TWAP calls
func BenchmarkJSON_TWAP(b *testing.B) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req TWAPRequestJSON
		json.NewDecoder(r.Body).Decode(&req)

		resp := TWAPResponseJSON{
			PoolAddress:    req.PoolAddress,
			Twap:           "1850.543200",
			TwapInverse:    "0.000540",
			StartBlock:     18000000,
			EndBlock:       18000300,
			StartTimestamp: 1700000000,
			EndTimestamp:   1700003600,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &http.Client{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reqBody, _ := json.Marshal(TWAPRequestJSON{
			PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
			TimeRange:   "1h",
		})

		resp, err := client.Post(server.URL, "application/json", bytes.NewReader(reqBody))
		if err != nil {
			b.Fatal(err)
		}

		var result TWAPResponseJSON
		json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()
	}
}

// BenchmarkPayloadSize_Protobuf measures protobuf message size
func BenchmarkPayloadSize_Protobuf(b *testing.B) {
	msg := &analyticsv1.PoolStatsResponse{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		SwapCount:   15000,
		MintCount:   500,
		BurnCount:   300,
		Volume0:     "1000000000000000000000",
		Volume1:     "500000000000",
		Fees0:       "50000000000000000",
		Fees1:       "25000000",
		TimeRange:   analyticsv1.TimeRange_TIME_RANGE_24H,
		FromBlock:   18000000,
		ToBlock:     18000300,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data, _ := proto.Marshal(msg)
		_ = data
	}

	// Report size
	data, _ := proto.Marshal(msg)
	b.ReportMetric(float64(len(data)), "bytes")
}

// BenchmarkPayloadSize_JSON measures JSON message size
func BenchmarkPayloadSize_JSON(b *testing.B) {
	msg := PoolStatsResponseJSON{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		SwapCount:   15000,
		MintCount:   500,
		BurnCount:   300,
		Volume0:     "1000000000000000000000",
		Volume1:     "500000000000",
		Fees0:       "50000000000000000",
		Fees1:       "25000000",
		TimeRange:   "24h",
		FromBlock:   18000000,
		ToBlock:     18000300,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data, _ := json.Marshal(msg)
		_ = data
	}

	// Report size
	data, _ := json.Marshal(msg)
	b.ReportMetric(float64(len(data)), "bytes")
}

// BenchmarkSerialization_Protobuf benchmarks protobuf serialization
func BenchmarkSerialization_Protobuf(b *testing.B) {
	msg := &analyticsv1.PoolStatsResponse{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		SwapCount:   15000,
		MintCount:   500,
		BurnCount:   300,
		Volume0:     "1000000000000000000000",
		Volume1:     "500000000000",
		Fees0:       "50000000000000000",
		Fees1:       "25000000",
		TimeRange:   analyticsv1.TimeRange_TIME_RANGE_24H,
		FromBlock:   18000000,
		ToBlock:     18000300,
	}

	b.Run("Marshal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			proto.Marshal(msg)
		}
	})

	data, _ := proto.Marshal(msg)
	b.Run("Unmarshal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var out analyticsv1.PoolStatsResponse
			proto.Unmarshal(data, &out)
		}
	})
}

// BenchmarkSerialization_JSON benchmarks JSON serialization
func BenchmarkSerialization_JSON(b *testing.B) {
	msg := PoolStatsResponseJSON{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		SwapCount:   15000,
		MintCount:   500,
		BurnCount:   300,
		Volume0:     "1000000000000000000000",
		Volume1:     "500000000000",
		Fees0:       "50000000000000000",
		Fees1:       "25000000",
		TimeRange:   "24h",
		FromBlock:   18000000,
		ToBlock:     18000300,
	}

	b.Run("Marshal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			json.Marshal(msg)
		}
	})

	data, _ := json.Marshal(msg)
	b.Run("Unmarshal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var out PoolStatsResponseJSON
			json.Unmarshal(data, &out)
		}
	})
}
