package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	"sagaindexer/services/tracker/internal/config"
	"sagaindexer/services/tracker/internal/domain"
	trackergrpc "sagaindexer/services/tracker/internal/grpc"
	"sagaindexer/services/tracker/internal/repository"
	"sagaindexer/services/tracker/internal/subscriber"
	"sagaindexer/shared/metrics"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("Shutting down...")
		cancel()
	}()

	if err := run(ctx); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	return runWithConfig(ctx, cfg)
}

func runWithConfig(ctx context.Context, cfg *config.Config) error {
	log.Printf("Starting tracker with %d pools", len(cfg.Pools))
	for _, pool := range cfg.Pools {
		log.Printf("  - %s", pool.Address.Hex())
	}

	db, err := repository.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()
	log.Printf("Database opened at %s", cfg.DBPath)

	client, err := subscriber.NewEthClient(cfg.RPCURL)
	if err != nil {
		return err
	}
	defer client.Close()
	log.Println("Connected to Ethereum node")

	return runWithDeps(ctx, cfg, db, client)
}

// runWithDeps runs the tracker with injected dependencies for testing.
func runWithDeps(ctx context.Context, cfg *config.Config, db *repository.DB, client subscriber.EthClient) error {
	// Start metrics server early so it's available during backfill
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", metrics.Handler())
		log.Println("Tracker metrics server starting on port 8085")
		if err := http.ListenAndServe(":8085", mux); err != nil {
			log.Printf("Error starting metrics server: %v", err)
		}
	}()

	eventRepo := repository.NewEventRepository(db)
	checkpointRepo := repository.NewCheckpointRepository(db)

	sub := subscriber.NewSubscriber(
		client,
		eventRepo,
		checkpointRepo,
		domain.PoolAddresses(cfg.Pools),
	)

	startBlock, err := sub.GetStartBlock(ctx, cfg.StartBlock)
	if err != nil {
		return err
	}

	currentBlock, err := client.BlockNumber(ctx)
	if err != nil {
		return err
	}

	log.Printf("Starting backfill from block %d to %d", startBlock, currentBlock)

	if err := sub.Backfill(ctx, startBlock, currentBlock); err != nil {
		return err
	}

	log.Println("Backfill complete")

	printStats(cfg, eventRepo)

	// Start gRPC server
	return startGRPCServer(ctx, cfg, eventRepo, checkpointRepo)
}

// startGRPCServer starts the gRPC server for the tracker service.
func startGRPCServer(ctx context.Context, cfg *config.Config, eventRepo *repository.EventRepository, checkpointRepo *repository.CheckpointRepository) error {
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(metrics.UnaryServerInterceptor("tracker")),
		grpc.MaxRecvMsgSize(100*1024*1024), // 100 MB
		grpc.MaxSendMsgSize(100*1024*1024), // 100 MB
	)
	trackerServer := trackergrpc.NewServer(eventRepo, checkpointRepo)
	trackerv1.RegisterTrackerServiceServer(grpcServer, trackerServer)
	reflection.Register(grpcServer)

	// Handle graceful shutdown
	go func() {
		<-ctx.Done()
		log.Println("Stopping gRPC server...")
		grpcServer.GracefulStop()
	}()

	log.Printf("gRPC server starting on port %s", cfg.GRPCPort)
	return grpcServer.Serve(lis)
}

func printStats(cfg *config.Config, eventRepo *repository.EventRepository) {
	for _, pool := range cfg.Pools {
		swapCount, _ := eventRepo.CountSwapsByPool(pool.Address)
		mintCount, _ := eventRepo.CountMintsByPool(pool.Address)
		burnCount, _ := eventRepo.CountBurnsByPool(pool.Address)
		log.Printf("Pool %s: %d swaps, %d mints, %d burns", pool.Address.Hex(), swapCount, mintCount, burnCount)
	}
}
