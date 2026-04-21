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

	// Advanced Analytics Gauges
	PoolImpermanentLoss = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "analytics_pool_impermanent_loss",
			Help: "Theoretical impermanent loss percentage",
		},
		[]string{"pool", "token0", "token1", "pool_name"},
	)

	PoolVolatility = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "analytics_pool_volatility",
			Help: "Realized price volatility",
		},
		[]string{"pool", "token0", "token1", "pool_name"},
	)

	PoolArbitrageIntensity = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "analytics_pool_arbitrage_intensity",
			Help: "Frequency of price deviations from TWAP",
		},
		[]string{"pool", "token0", "token1", "pool_name"},
	)

	PoolCapitalEfficiency = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "analytics_pool_capital_efficiency",
			Help: "Volume / Liquidity ratio",
		},
		[]string{"pool", "token0", "token1", "pool_name"},
	)

	PoolVolume24h = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "analytics_pool_volume_24h_total",
			Help: "Total volume in token0 over last 24h",
		},
		[]string{"pool", "token0", "token1", "pool_name"},
	)
)

var (
	// NetworkTip tracks the latest block number on the blockchain network.
	NetworkTip = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "tracker_network_tip",
			Help: "Latest block number on the blockchain network",
		},
	)

	// SagaStepDuration tracks the duration of individual saga steps.
	SagaStepDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "saga_step_duration_seconds",
			Help:    "Duration of individual saga steps in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"saga_name", "step_name", "action", "success"},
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
		PoolImpermanentLoss,
		PoolVolatility,
		PoolArbitrageIntensity,
		PoolCapitalEfficiency,
		PoolVolume24h,
		NetworkTip,
		SagaStepDuration,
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

// SetNetworkTip sets the latest block number on the blockchain network.
func SetNetworkTip(block uint64) {
	NetworkTip.Set(float64(block))
}

// SetCircuitBreakerState sets the circuit breaker state.
func SetCircuitBreakerState(name string, state int) {
	CircuitBreakerState.WithLabelValues(name).Set(float64(state))
}

// RecordSagaExecution records a saga execution.
func RecordSagaExecution(sagaName, status string) {
	SagaExecutions.WithLabelValues(sagaName, status).Inc()
}

// RecordSagaStepDuration records the duration of a saga step.
func RecordSagaStepDuration(sagaName, stepName, action string, success bool, duration time.Duration) {
	status := "true"
	if !success {
		status = "false"
	}
	SagaStepDuration.WithLabelValues(sagaName, stepName, action, status).Observe(duration.Seconds())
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

// SetPoolAdvancedMetrics sets the advanced DeFi metrics for a pool.
func SetPoolAdvancedMetrics(pool, t0, t1, name string, il, vol, arb, eff, vol24h float64) {
	PoolImpermanentLoss.WithLabelValues(pool, t0, t1, name).Set(il)
	PoolVolatility.WithLabelValues(pool, t0, t1, name).Set(vol)
	PoolArbitrageIntensity.WithLabelValues(pool, t0, t1, name).Set(arb)
	PoolCapitalEfficiency.WithLabelValues(pool, t0, t1, name).Set(eff)
	PoolVolume24h.WithLabelValues(pool, t0, t1, name).Set(vol24h)
}
