package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	"sagaindexer/shared/metrics"

	adaptor "github.com/gofiber/adaptor/v2"
	fiber "github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	trackerURL := os.Getenv("TRACKER_GRPC_URL")
	if trackerURL == "" {
		log.Fatal("TRACKER_GRPC_URL is required")
	}

	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "8083"
	}

	// Connect to tracker gRPC service
	trackerConn, err := grpc.NewClient(
		trackerURL,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(100*1024*1024)), // 100 MB
	)
	if err != nil {
		log.Fatalf("Failed to connect to tracker: %v", err)
	}
	defer trackerConn.Close()

	trackerClient := trackerv1.NewTrackerServiceClient(trackerConn)

	app := fiber.New(fiber.Config{
		AppName:               "Tracker HTTP",
		DisableStartupMessage: true,
	})
	app.Use(recover.New())
	app.Use(metrics.FiberMiddleware("tracker-http")) // Add metrics middleware

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "healthy"})
	})
	app.Get("/metrics", adaptor.HTTPHandler(metrics.Handler()))

	// Register routes
	api := app.Group("/api/v1")
	api.Get("/pools/:pool/events", getEventsHandler(trackerClient))
	api.Get("/checkpoints", getCheckpointsHandler(trackerClient))

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down...")
		_ = app.Shutdown()
	}()

	log.Printf("Tracker HTTP server starting on port %s", httpPort)
	if err := app.Listen(":" + httpPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEventsHandler(client trackerv1.TrackerServiceClient) fiber.Handler {
	return func(c *fiber.Ctx) error {
		pool := c.Params("pool")
		fromBlock := c.QueryInt("from_block", 0)
		toBlock := c.QueryInt("to_block", 0)

		if toBlock == 0 {
			toBlock = int(^uint64(0) >> 1) // Max int
		}

		req := &trackerv1.GetEventsRequest{
			PoolAddress: pool,
			FromBlock:   uint64(fromBlock),
			ToBlock:     uint64(toBlock),
		}

		resp, err := client.GetEvents(context.Background(), req)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(resp)
	}
}

func getCheckpointsHandler(client trackerv1.TrackerServiceClient) fiber.Handler {
	return func(c *fiber.Ctx) error {
		resp, err := client.GetCheckpoints(context.Background(), &trackerv1.GetCheckpointsRequest{})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(resp)
	}
}
