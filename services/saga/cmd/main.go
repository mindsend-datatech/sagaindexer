package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"
	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	"sagaindexer/services/saga/internal/circuitbreaker"
	"sagaindexer/services/saga/internal/config"
	"sagaindexer/services/saga/internal/orchestrator"
	"sagaindexer/services/saga/internal/repository"
	"sagaindexer/shared/auth"
	"sagaindexer/shared/metrics"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("Shutting down...")
		cancel()
	}()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize gRPC clients with mTLS
	trackerConn, err := dialService(cfg.TrackerGRPCURL, cfg)
	if err != nil {
		log.Fatalf("Failed to connect to tracker: %v", err)
	}
	defer func() { _ = trackerConn.Close() }()
	trackerClient := trackerv1.NewTrackerServiceClient(trackerConn)

	analyticsConn, err := dialService(cfg.AnalyticsGRPCURL, cfg)
	if err != nil {
		log.Fatalf("Failed to connect to analytics: %v", err)
	}
	defer func() { _ = analyticsConn.Close() }()
	analyticsClient := analyticsv1.NewAnalyticsServiceClient(analyticsConn)

	// Initialize components
	// TODO: Replace with persistent repository (PostgreSQL/SQLite) for production resilience.
	// Current implementation uses in-memory logging for POC performance benchmarking.
	sagaRepo := repository.NewMemorySagaLogRepository()
	trackerCB := circuitbreaker.New("tracker", circuitbreaker.Config{
		FailureThreshold: 5,
		ResetTimeout:     30 * time.Second,
	})

	// Start metrics server
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", metrics.Handler())
		port := os.Getenv("METRICS_PORT")
		if port == "" {
			port = "8086"
		}
		log.Printf("Saga metrics server starting on port %s", port)
		if err := http.ListenAndServe(":"+port, mux); err != nil {
			log.Printf("Error starting saga metrics server: %v", err)
		}
	}()

	log.Println("Saga orchestrator initialized")

	// Example: Create a block processing saga
	saga := createBlockProcessingSaga(trackerCB, trackerClient, analyticsClient)
	log.Printf("Created saga: %s", saga.Name())

	// Save saga to repository
	sagaLog := &repository.SagaLog{
		SagaID:    fmt.Sprintf("saga-%d", time.Now().Unix()),
		SagaName:  saga.Name(),
		State:     "pending",
		StartedAt: time.Now(),
	}
	_ = sagaRepo.Save(sagaLog)

	// Execute the saga
	go func() {
		log.Println("Executing saga...")
		if err := saga.Execute(ctx); err != nil {
			log.Printf("Saga execution failed: %v", err)
		} else {
			log.Println("Saga execution completed.")
		}
	}()

	<-ctx.Done()
	log.Println("Saga orchestrator stopped")
}

func dialService(url string, cfg *config.Config) (*grpc.ClientConn, error) {
	opts := []grpc.DialOption{
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(100 * 1024 * 1024)),
	}

	if cfg.TLSCert != "" && cfg.TLSKey != "" && cfg.TLSCA != "" {
		creds, err := auth.LoadClientCredentials(cfg.TLSCert, cfg.TLSKey, cfg.TLSCA)
		if err != nil {
			return nil, err
		}
		opts = append(opts, grpc.WithTransportCredentials(creds))
		log.Printf("mTLS enabled for connection to %s", url)
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
		log.Printf("WARNING: insecure connection to %s", url)
	}

	return grpc.NewClient(url, opts...)
}

func createBlockProcessingSaga(
	trackerCB *circuitbreaker.CircuitBreaker,
	trackerClient trackerv1.TrackerServiceClient,
	analyticsClient analyticsv1.AnalyticsServiceClient,
) *orchestrator.Saga {
	saga := orchestrator.New("pool-health-check")

	// Step 1: Check tracker health
	saga.AddStep(orchestrator.Step{
		Name:       "check-tracker-checkpoints",
		MaxRetries: 3,
		Execute: func(ctx context.Context) error {
			_, err := trackerCB.Execute(func() (interface{}, error) {
				return trackerClient.GetCheckpoints(ctx, &trackerv1.GetCheckpointsRequest{})
			})
			return err
		},
		Compensate: func(ctx context.Context) error {
			log.Println("Saga: tracker health check failed")
			return nil
		},
	})

	// Step 2: Validate analytics
	saga.AddStep(orchestrator.Step{
		Name:       "validate-analytics",
		MaxRetries: 1,
		Execute: func(ctx context.Context) error {
			// Just a ping-like call to ensure analytics can talk to tracker
			// Using a random pool address for health check
			_, err := analyticsClient.GetPoolStats(ctx, &analyticsv1.PoolStatsRequest{
				PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8", // USDC/ETH
				TimeRange:   analyticsv1.TimeRange_TIME_RANGE_1H,
			})
			return err
		},
		Compensate: func(ctx context.Context) error {
			log.Println("Saga: analytics validation failed")
			return nil
		},
	})

	return saga
}
