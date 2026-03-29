package main

import (
	"context"
	"log"
	"net/http" // Add this import
	"os"
	"os/signal"
	"syscall"
	"time"

	"sagaindexer/services/saga/internal/circuitbreaker"
	"sagaindexer/services/saga/internal/orchestrator"
	"sagaindexer/services/saga/internal/repository"
	"sagaindexer/shared/metrics" // Add this import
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

	// Initialize components
	sagaRepo := repository.NewMemorySagaLogRepository()
	trackerCB := circuitbreaker.New("tracker", circuitbreaker.Config{
		FailureThreshold: 5,
		ResetTimeout:     30 * time.Second,
	})

	// Start metrics server
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", metrics.Handler())
		log.Println("Saga metrics server starting on port 8086") // Using 8086 for saga metrics
		if err := http.ListenAndServe(":8086", mux); err != nil {
			log.Printf("Error starting saga metrics server: %v", err)
		}
	}()

	log.Println("Saga orchestrator initialized")
	log.Printf("Tracker circuit breaker state: %s", trackerCB.State())

	// Example: Create a block processing saga
	saga := createBlockProcessingSaga(trackerCB)
	log.Printf("Created saga: %s", saga.Name())

	// Save saga to repository
	sagaLog := &repository.SagaLog{
		SagaID:    "saga-1",
		SagaName:  saga.Name(),
		State:     "pending",
		StartedAt: time.Now(),
	}
	sagaRepo.Save(sagaLog)

	// Explicitly execute the saga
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

// createBlockProcessingSaga creates a saga for processing a block.
func createBlockProcessingSaga(trackerCB *circuitbreaker.CircuitBreaker) *orchestrator.Saga {
	saga := orchestrator.New("block-processing")

	saga.AddStep(orchestrator.Step{
		Name:       "fetch-logs",
		MaxRetries: 3,
		Execute: func(ctx context.Context) error {
			_, err := trackerCB.Execute(func() (interface{}, error) {
				// Simulated: fetch logs from Ethereum
				log.Println("Fetching logs from Ethereum...")
				return nil, nil
			})
			return err
		},
		Compensate: func(ctx context.Context) error {
			log.Println("Marking block as failed for retry...")
			return nil
		},
	})

	saga.AddStep(orchestrator.Step{
		Name:       "decode-events",
		MaxRetries: 1,
		Execute: func(ctx context.Context) error {
			log.Println("Decoding events...")
			return nil
		},
		Compensate: func(ctx context.Context) error {
			log.Println("Logging decode error...")
			return nil
		},
	})

	saga.AddStep(orchestrator.Step{
		Name:       "persist-events",
		MaxRetries: 2,
		Execute: func(ctx context.Context) error {
			log.Println("Persisting events to database...")
			return nil
		},
		Compensate: func(ctx context.Context) error {
			log.Println("Rolling back database transaction...")
			return nil
		},
	})

	saga.AddStep(orchestrator.Step{
		Name:       "update-checkpoint",
		MaxRetries: 2,
		Execute: func(ctx context.Context) error {
			log.Println("Updating checkpoint...")
			return nil
		},
		Compensate: func(ctx context.Context) error {
			log.Println("Reverting checkpoint...")
			return nil
		},
	})

	saga.AddStep(orchestrator.Step{
		Name:       "notify-analytics",
		MaxRetries: 3,
		Execute: func(ctx context.Context) error {
			log.Println("Notifying analytics service...")
			return nil
		},
		Compensate: func(ctx context.Context) error {
			log.Println("Queuing notification for retry...")
			return nil
		},
	})

	return saga
}
