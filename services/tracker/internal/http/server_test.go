package http

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	trackergrpc "sagaindexer/services/tracker/internal/grpc"
	"sagaindexer/services/tracker/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestApp(t *testing.T) *fiber.App {
	db, err := repository.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	eventRepo := repository.NewEventRepository(db)
	checkpointRepo := repository.NewCheckpointRepository(db)

	grpcServer := trackergrpc.NewServer(eventRepo, checkpointRepo)
	httpServer := NewServer(grpcServer)

	app := fiber.New()
	httpServer.RegisterRoutes(app)
	return app
}

func TestServer_GetEvents_InvalidPool(t *testing.T) {
	app := setupTestApp(t)

	req := httptest.NewRequest("GET", "/api/v1/pools/invalid/events", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, 500, resp.StatusCode)
}

func TestServer_GetEvents_ValidPool(t *testing.T) {
	app := setupTestApp(t)

	req := httptest.NewRequest("GET", "/api/v1/pools/0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8/events?from_block=0&to_block=100", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, 200, resp.StatusCode)

	var result trackerv1.GetEventsResponse
	_ = json.NewDecoder(resp.Body).Decode(&result)
	assert.Empty(t, result.Events) // No events in empty DB
}

func TestServer_GetCheckpoints(t *testing.T) {
	app := setupTestApp(t)

	req := httptest.NewRequest("GET", "/api/v1/checkpoints", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, 200, resp.StatusCode)

	var result trackerv1.GetCheckpointsResponse
	_ = json.NewDecoder(resp.Body).Decode(&result)
	assert.Empty(t, result.Checkpoints)
}

func TestParseEventTypes(t *testing.T) {
	tests := []struct {
		input    string
		expected []trackerv1.EventType
	}{
		{"", nil},
		{"swap", []trackerv1.EventType{trackerv1.EventType_EVENT_TYPE_SWAP}},
		{"mint", []trackerv1.EventType{trackerv1.EventType_EVENT_TYPE_MINT}},
		{"burn", []trackerv1.EventType{trackerv1.EventType_EVENT_TYPE_BURN}},
		{"swap,mint", []trackerv1.EventType{
			trackerv1.EventType_EVENT_TYPE_SWAP,
			trackerv1.EventType_EVENT_TYPE_MINT,
		}},
		{"swap,mint,burn", []trackerv1.EventType{
			trackerv1.EventType_EVENT_TYPE_SWAP,
			trackerv1.EventType_EVENT_TYPE_MINT,
			trackerv1.EventType_EVENT_TYPE_BURN,
		}},
		{"invalid", []trackerv1.EventType{}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := parseEventTypes(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
