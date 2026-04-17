package benchmark

import (
	"context"
	"net"
	"testing"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"
	"sagaindexer/shared/auth"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type mtlsMockServer struct {
	analyticsv1.UnimplementedAnalyticsServiceServer
}

func (s *mtlsMockServer) GetPoolStats(ctx context.Context, req *analyticsv1.PoolStatsRequest) (*analyticsv1.PoolStatsResponse, error) {
	return &analyticsv1.PoolStatsResponse{PoolAddress: req.PoolAddress}, nil
}

func BenchmarkGRPC_mTLSOverhead(b *testing.B) {
	// 1. Setup Insecure Server
	insecureLis, _ := net.Listen("tcp", "127.0.0.1:0")
	insecureSrv := grpc.NewServer()
	analyticsv1.RegisterAnalyticsServiceServer(insecureSrv, &mtlsMockServer{})
	go func() { _ = insecureSrv.Serve(insecureLis) }()
	defer insecureSrv.Stop()

	insecureConn, _ := grpc.NewClient(insecureLis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer insecureConn.Close()
	insecureClient := analyticsv1.NewAnalyticsServiceClient(insecureConn)

	// 2. Setup mTLS Server (using portable relative paths)
	// Note: we assume the benchmark is run from the benchmark/ directory
	certFile := "../gateway/certs/tracker.crt"
	keyFile := "../gateway/certs/tracker.key"
	caFile := "../gateway/certs/ca.crt"

	mtlsLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		b.Fatalf("Failed to listen for mtls: %v", err)
	}
	
	mtlsSrvCreds, _ := auth.LoadServerCredentials(certFile, keyFile, caFile)
	mtlsSrv := grpc.NewServer(grpc.Creds(mtlsSrvCreds))
	analyticsv1.RegisterAnalyticsServiceServer(mtlsSrv, &mtlsMockServer{})
	go func() { _ = mtlsSrv.Serve(mtlsLis) }()
	defer mtlsSrv.Stop()

	mtlsCliCreds, _ := auth.LoadClientCredentials(certFile, keyFile, caFile)
	mtlsConn, err := grpc.NewClient(mtlsLis.Addr().String(), grpc.WithTransportCredentials(mtlsCliCreds))
	if err != nil {
		b.Fatalf("Failed to dial mtls: %v", err)
	}
	defer mtlsConn.Close()
	mtlsClient := analyticsv1.NewAnalyticsServiceClient(mtlsConn)

	ctx := context.Background()
	req := &analyticsv1.PoolStatsRequest{PoolAddress: "0x123"}

	b.Run("Insecure", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = insecureClient.GetPoolStats(ctx, req)
		}
	})

	b.Run("mTLS", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = mtlsClient.GetPoolStats(ctx, req)
		}
	})
}
