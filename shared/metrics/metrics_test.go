package metrics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRecordHTTPRequest(t *testing.T) {
	RecordHTTPRequest("auth", "GET", "/health", "200", 100*time.Millisecond)
	// No panic means success - metrics are recorded
}

func TestRecordGRPCRequest(t *testing.T) {
	RecordGRPCRequest("tracker", "GetEvents", "OK", 50*time.Millisecond)
}

func TestRecordEvent(t *testing.T) {
	RecordEvent("swap", "0x123")
	RecordEvent("mint", "0x123")
	RecordEvent("burn", "0x123")
}

func TestSetBlockIndexed(t *testing.T) {
	SetBlockIndexed("0x123", 12345678)
}

func TestSetCircuitBreakerState(t *testing.T) {
	SetCircuitBreakerState("tracker-rpc", 0) // closed
	SetCircuitBreakerState("tracker-rpc", 1) // open
	SetCircuitBreakerState("tracker-rpc", 2) // half-open
}

func TestRecordSagaExecution(t *testing.T) {
	RecordSagaExecution("block-processing", "completed")
	RecordSagaExecution("block-processing", "compensated")
	RecordSagaExecution("block-processing", "failed")
}

func TestHandler(t *testing.T) {
	handler := Handler()
	assert.NotNil(t, handler)
}
