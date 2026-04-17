package benchmark

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
)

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

type mockAnalyticsServer struct {
	analyticsv1.UnimplementedAnalyticsServiceServer
}

func (s *mockAnalyticsServer) GetTWAP(ctx context.Context, req *analyticsv1.TWAPRequest) (*analyticsv1.TWAPResponse, error) {
	return &analyticsv1.TWAPResponse{
		PoolAddress: req.PoolAddress, Twap: "1850.5", TwapInverse: "0.0005",
		StartBlock: 18000000, EndBlock: 18000300,
	}, nil
}

func BenchmarkSerialization_Protobuf(b *testing.B) {
	msg := &analyticsv1.PoolStatsResponse{PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8", SwapCount: 15000}
	b.Run("Marshal", func(b *testing.B) {
		for i := 0; i < b.N; i++ { _, _ = proto.Marshal(msg) }
	})
	data, _ := proto.Marshal(msg)
	b.Run("Unmarshal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var out analyticsv1.PoolStatsResponse
			_ = proto.Unmarshal(data, &out)
		}
	})
}

func BenchmarkSerialization_JSON(b *testing.B) {
	msg := PoolStatsResponseJSON{PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8", SwapCount: 15000}
	b.Run("Marshal", func(b *testing.B) {
		for i := 0; i < b.N; i++ { _, _ = json.Marshal(msg) }
	})
	data, _ := json.Marshal(msg)
	b.Run("Unmarshal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var out PoolStatsResponseJSON
			_ = json.Unmarshal(data, &out)
		}
	})
}

func BenchmarkE2E_GRPC(b *testing.B) {
	lis, _ := net.Listen("tcp", "127.0.0.1:0")
	srv := grpc.NewServer()
	analyticsv1.RegisterAnalyticsServiceServer(srv, &mockAnalyticsServer{})
	go func() { _ = srv.Serve(lis) }()
	defer srv.Stop()
	conn, _ := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer conn.Close()
	client := analyticsv1.NewAnalyticsServiceClient(conn)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = client.GetTWAP(context.Background(), &analyticsv1.TWAPRequest{PoolAddress: "0x0"})
	}
}

func BenchmarkE2E_JSON(b *testing.B) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(TWAPResponseJSON{})
	}))
	defer ts.Close()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = http.Get(ts.URL)
	}
}

func BenchmarkE2E_Parallel_GRPC(b *testing.B) {
	lis, _ := net.Listen("tcp", "127.0.0.1:0")
	srv := grpc.NewServer()
	analyticsv1.RegisterAnalyticsServiceServer(srv, &mockAnalyticsServer{})
	go func() { _ = srv.Serve(lis) }()
	defer srv.Stop()
	conn, _ := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer conn.Close()
	client := analyticsv1.NewAnalyticsServiceClient(conn)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = client.GetTWAP(context.Background(), &analyticsv1.TWAPRequest{PoolAddress: "0x0"})
		}
	})
}

func BenchmarkE2E_Parallel_JSON(b *testing.B) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(TWAPResponseJSON{})
	}))
	defer ts.Close()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = http.Get(ts.URL)
		}
	})
}

func BenchmarkBatchSize(b *testing.B) {
	for _, size := range []int{1, 10, 100, 500, 1000} {
		b.Run(fmt.Sprintf("Size-%d", size), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				for j := 0; j < size; j++ { _ = fmt.Sprintf("%d", j) }
			}
		})
	}
}
