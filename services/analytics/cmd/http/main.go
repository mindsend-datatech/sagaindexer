package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	analyticsgrpc "sagaindexer/services/analytics/internal/grpc"
	analyticshttp "sagaindexer/services/analytics/internal/http"
	"sagaindexer/shared/metrics"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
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
		httpPort = "8082"
	}

	// Connect to tracker gRPC service
	trackerConn, err := grpc.NewClient(
		trackerURL,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Failed to connect to tracker: %v", err)
	}
	defer trackerConn.Close()

	trackerClient := trackerv1.NewTrackerServiceClient(trackerConn)

	grpcServer := analyticsgrpc.NewServer(trackerClient)
	httpServer := analyticshttp.NewServer(grpcServer)

	app := fiber.New(fiber.Config{
		AppName:               "Analytics HTTP",
		DisableStartupMessage: true,
	})
	app.Use(recover.New())
	app.Use(metrics.FiberMiddleware("analytics-http")) // Add metrics middleware

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "healthy"})
	})
	app.Get("/metrics", adaptor.HTTPHandler(metrics.Handler()))

	httpServer.RegisterRoutes(app)

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down...")
		_ = app.Shutdown()
	}()

	log.Printf("Analytics HTTP server starting on port %s", httpPort)
	if err := app.Listen(":" + httpPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
