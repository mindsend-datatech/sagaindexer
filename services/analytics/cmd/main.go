package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"
	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	"sagaindexer/services/analytics/internal/config"
	analyticsgrpc "sagaindexer/services/analytics/internal/grpc"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	server, cleanup, err := setupServer(cfg)
	if err != nil {
		log.Fatalf("Failed to setup server: %v", err)
	}
	defer cleanup()

	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down...")
		server.GracefulStop()
	}()

	log.Printf("Analytics service starting on port %s", cfg.GRPCPort)
	if err := server.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

// setupServer creates the gRPC server with all dependencies.
func setupServer(cfg *config.Config) (*grpc.Server, func(), error) {
	// Connect to tracker service
	trackerConn, err := grpc.NewClient(
		cfg.TrackerGRPCURL,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, nil, err
	}

	trackerClient := trackerv1.NewTrackerServiceClient(trackerConn)

	// Create gRPC server
	grpcServer := grpc.NewServer()
	analyticsServer := analyticsgrpc.NewServer(trackerClient)
	analyticsv1.RegisterAnalyticsServiceServer(grpcServer, analyticsServer)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	cleanup := func() {
		trackerConn.Close()
	}

	return grpcServer, cleanup, nil
}
