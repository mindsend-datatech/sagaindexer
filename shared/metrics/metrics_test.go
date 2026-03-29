package metrics

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

func TestUnaryServerInterceptor(t *testing.T) {
	interceptor := UnaryServerInterceptor("test-service")
	ctx := context.Background()
	req := "test-request"
	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/TestMethod",
	}

	t.Run("Success", func(t *testing.T) {
		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return "test-response", nil
		}

		resp, err := interceptor(ctx, req, info, handler)
		require.NoError(t, err)
		assert.Equal(t, "test-response", resp)
	})

	t.Run("Error", func(t *testing.T) {
		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return nil, errors.New("test-error")
		}

		resp, err := interceptor(ctx, req, info, handler)
		require.Error(t, err)
		assert.Nil(t, resp)
	})
}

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
