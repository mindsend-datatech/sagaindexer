package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"context"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"
	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	"sagaindexer/services/analytics/internal/config"
	analyticsgrpc "sagaindexer/services/analytics/internal/grpc"
	"sagaindexer/services/analytics/internal/exporter"
	"sagaindexer/services/analytics/internal/metadata"
	"sagaindexer/shared/auth"
	"sagaindexer/shared/metrics"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	server, trackerClient, cleanup, err := setupServer(cfg)
	if err != nil {
		log.Fatalf("Failed to setup server: %v", err)
	}
	defer cleanup()

	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Metrics endpoint (background)
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", metrics.Handler())
		log.Println("Analytics metrics server starting on port 8084")
		_ = http.ListenAndServe(":8084", mux)
	}()

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down...")
		server.GracefulStop()
	}()

	// Start metrics exporter for configured pools
	if poolAddrs := os.Getenv("POOL_ADDRESSES"); poolAddrs != "" {
		pools := strings.Split(poolAddrs, ",")
		metaClient, err := metadata.NewClient(cfg.RPCURL, cfg.RedisURL)
		if err != nil {
			log.Printf("Warning: failed to initialize metadata client: %v", err)
		} else {
			exp := exporter.NewMetricsExporter(trackerClient, metaClient, pools, 300*time.Second)
			go exp.Start(context.Background())
		}
	}

	log.Printf("Analytics service starting on port %s", cfg.GRPCPort)
	if err := server.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

// setupServer creates the gRPC server with all dependencies.
func setupServer(cfg *config.Config) (*grpc.Server, trackerv1.TrackerServiceClient, func(), error) {
	// Setup tracker client credentials
	dialOpts := []grpc.DialOption{
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(100 * 1024 * 1024)),
	}

	if cfg.TLSCert != "" && cfg.TLSKey != "" && cfg.TLSCA != "" {
		creds, err := auth.LoadClientCredentials(cfg.TLSCert, cfg.TLSKey, cfg.TLSCA)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("load client mTLS credentials: %w", err)
		}
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(creds))
		log.Println("mTLS enabled for tracker client connection")
	} else {
		// Use insecure for local dev if TLS not configured
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(insecure.NewCredentials()))
		log.Println("WARNING: mTLS is not enabled for tracker client (using insecure)")
	}

	// Connect to tracker service
	trackerConn, err := grpc.NewClient(cfg.TrackerGRPCURL, dialOpts...)
	if err != nil {
		return nil, nil, nil, err
	}

	trackerClient := trackerv1.NewTrackerServiceClient(trackerConn)

	// Setup server credentials
	serverOpts := []grpc.ServerOption{
		grpc.UnaryInterceptor(metrics.UnaryServerInterceptor("analytics")),
	}

	if cfg.TLSCert != "" && cfg.TLSKey != "" && cfg.TLSCA != "" {
		creds, err := auth.LoadServerCredentials(cfg.TLSCert, cfg.TLSKey, cfg.TLSCA)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("load server mTLS credentials: %w", err)
		}
		serverOpts = append(serverOpts, grpc.Creds(creds))
		log.Println("mTLS enabled for analytics server")
	} else {
		log.Println("WARNING: mTLS is not enabled for analytics server")
	}

	// Create gRPC server
	grpcServer := grpc.NewServer(serverOpts...)
	analyticsServer := analyticsgrpc.NewServer(trackerClient)
	analyticsv1.RegisterAnalyticsServiceServer(grpcServer, analyticsServer)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	cleanup := func() {
		trackerConn.Close()
	}

	return grpcServer, trackerClient, cleanup, nil
}
