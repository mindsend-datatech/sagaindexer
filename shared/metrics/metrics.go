package metrics

import (
	"context"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
)

var (
	// RequestDuration tracks HTTP request latency.
	RequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "method", "path", "status"},
	)

	// RequestTotal counts total HTTP requests.
	RequestTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"service", "method", "path", "status"},
	)

	// GRPCRequestDuration tracks gRPC request latency.
	GRPCRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "grpc_request_duration_seconds",
			Help:    "gRPC request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "method", "status"},
	)

	// GRPCRequestTotal counts total gRPC requests.
	GRPCRequestTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_requests_total",
			Help: "Total number of gRPC requests",
		},
		[]string{"service", "method", "status"},
	)

	// EventsProcessed counts blockchain events processed by tracker.
	EventsProcessed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "tracker_events_processed_total",
			Help: "Total blockchain events processed",
		},
		[]string{"event_type", "pool"},
	)

	// BlocksIndexed tracks the latest block indexed per pool.
	BlocksIndexed = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tracker_blocks_indexed",
			Help: "Latest block number indexed per pool",
		},
		[]string{"pool"},
	)

	// CircuitBreakerState tracks circuit breaker states.
	CircuitBreakerState = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "circuit_breaker_state",
			Help: "Circuit breaker state (0=closed, 1=open, 2=half-open)",
		},
		[]string{"name"},
	)

	// SagaExecutions counts saga executions by status.
	SagaExecutions = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "saga_executions_total",
			Help: "Total saga executions",
		},
		[]string{"saga_name", "status"},
	)

	// ActiveSessions tracks active user sessions.
	ActiveSessions = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "auth_active_sessions",
			Help: "Number of active user sessions",
		},
	)

	// DatabaseConnections tracks active database connections.
	DatabaseConnections = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "database_connections",
			Help: "Number of database connections",
		},
		[]string{"service", "state"},
	)
)

func init() {
	prometheus.MustRegister(
		RequestDuration,
		RequestTotal,
		GRPCRequestDuration,
		GRPCRequestTotal,
		EventsProcessed,
		BlocksIndexed,
		CircuitBreakerState,
		SagaExecutions,
		ActiveSessions,
		DatabaseConnections,
	)
}

// Handler returns the Prometheus metrics HTTP handler.
func Handler() http.Handler {
	return promhttp.Handler()
}

// RecordHTTPRequest records an HTTP request metric.
func RecordHTTPRequest(service, method, path, status string, duration time.Duration) {
	RequestDuration.WithLabelValues(service, method, path, status).Observe(duration.Seconds())
	RequestTotal.WithLabelValues(service, method, path, status).Inc()
}

// RecordGRPCRequest records a gRPC request metric.
func RecordGRPCRequest(service, method, status string, duration time.Duration) {
	GRPCRequestDuration.WithLabelValues(service, method, status).Observe(duration.Seconds())
	GRPCRequestTotal.WithLabelValues(service, method, status).Inc()
}

// RecordEvent records a processed blockchain event.
func RecordEvent(eventType, pool string) {
	EventsProcessed.WithLabelValues(eventType, pool).Inc()
}

// SetBlockIndexed sets the latest indexed block for a pool.
func SetBlockIndexed(pool string, block uint64) {
	BlocksIndexed.WithLabelValues(pool).Set(float64(block))
}

// SetCircuitBreakerState sets the circuit breaker state.
func SetCircuitBreakerState(name string, state int) {
	CircuitBreakerState.WithLabelValues(name).Set(float64(state))
}

// RecordSagaExecution records a saga execution.
func RecordSagaExecution(sagaName, status string) {
	SagaExecutions.WithLabelValues(sagaName, status).Inc()
}

// UnaryServerInterceptor returns a new unary server interceptor that records metrics.
func UnaryServerInterceptor(service string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		status := "ok"
		if err != nil {
			status = "error"
		}
		RecordGRPCRequest(service, info.FullMethod, status, time.Since(start))
		return resp, err
	}
}
