package http

import (
	"strconv"
	"strings"

	trackerv1 "sagaindexer/gen/proto/tracker/v1"
	trackergrpc "sagaindexer/services/tracker/internal/grpc"

	"github.com/gofiber/fiber/v2"
)

// Server provides HTTP endpoints for the tracker service.
type Server struct {
	grpcServer *trackergrpc.Server
}

// NewServer creates a new HTTP server wrapping the gRPC server.
func NewServer(grpcServer *trackergrpc.Server) *Server {
	return &Server{grpcServer: grpcServer}
}

// RegisterRoutes registers HTTP routes on the Fiber app.
func (s *Server) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	api.Get("/pools/:pool/events", s.getEvents)
	api.Get("/checkpoints", s.getCheckpoints)
}

func (s *Server) getEvents(c *fiber.Ctx) error {
	pool := c.Params("pool")
	fromBlock, _ := strconv.ParseUint(c.Query("from_block", "0"), 10, 64)
	toBlock, _ := strconv.ParseUint(c.Query("to_block", "0"), 10, 64)
	eventTypesStr := c.Query("event_types", "")

	if toBlock == 0 {
		toBlock = ^uint64(0) // Max uint64
	}

	eventTypes := parseEventTypes(eventTypesStr)

	req := &trackerv1.GetEventsRequest{
		PoolAddress: pool,
		FromBlock:   fromBlock,
		ToBlock:     toBlock,
		EventTypes:  eventTypes,
	}

	resp, err := s.grpcServer.GetEvents(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(resp)
}

func (s *Server) getCheckpoints(c *fiber.Ctx) error {
	req := &trackerv1.GetCheckpointsRequest{}

	resp, err := s.grpcServer.GetCheckpoints(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(resp)
}

func parseEventTypes(s string) []trackerv1.EventType {
	if s == "" {
		return nil // All types
	}

	parts := strings.Split(s, ",")
	types := make([]trackerv1.EventType, 0, len(parts))

	for _, part := range parts {
		switch strings.TrimSpace(strings.ToLower(part)) {
		case "swap":
			types = append(types, trackerv1.EventType_EVENT_TYPE_SWAP)
		case "mint":
			types = append(types, trackerv1.EventType_EVENT_TYPE_MINT)
		case "burn":
			types = append(types, trackerv1.EventType_EVENT_TYPE_BURN)
		}
	}

	return types
}
