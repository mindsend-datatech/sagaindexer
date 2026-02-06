package http

import (
	"strconv"

	analyticsv1 "sagaindexer/gen/proto/analytics/v1"
	analyticsgrpc "sagaindexer/services/analytics/internal/grpc"

	"github.com/gofiber/fiber/v2"
)

// Server provides HTTP endpoints for the analytics service.
type Server struct {
	grpcServer *analyticsgrpc.Server
}

// NewServer creates a new HTTP server wrapping the gRPC server.
func NewServer(grpcServer *analyticsgrpc.Server) *Server {
	return &Server{grpcServer: grpcServer}
}

// RegisterRoutes registers HTTP routes on the Fiber app.
func (s *Server) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	api.Get("/pools/:pool/twap", s.getTWAP)
	api.Get("/pools/:pool/liquidity", s.getLiquidityDistribution)
	api.Get("/pools/:pool/stats", s.getPoolStats)
}

func (s *Server) getTWAP(c *fiber.Ctx) error {
	pool := c.Params("pool")
	timeRange := c.Query("time_range", "1h")

	tr := parseTimeRange(timeRange)

	req := &analyticsv1.TWAPRequest{
		PoolAddress: pool,
		TimeRange:   tr,
	}

	resp, err := s.grpcServer.GetTWAP(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(resp)
}

func (s *Server) getLiquidityDistribution(c *fiber.Ctx) error {
	pool := c.Params("pool")
	rangeTicks, _ := strconv.Atoi(c.Query("range_ticks", "20"))
	tickSpacing, _ := strconv.Atoi(c.Query("tick_spacing", "0"))

	req := &analyticsv1.LiquidityDistributionRequest{
		PoolAddress: pool,
		RangeTicks:  int32(rangeTicks),
		TickSpacing: int32(tickSpacing),
	}

	resp, err := s.grpcServer.GetLiquidityDistribution(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(resp)
}

func (s *Server) getPoolStats(c *fiber.Ctx) error {
	pool := c.Params("pool")
	timeRange := c.Query("time_range", "24h")

	tr := parseTimeRange(timeRange)

	req := &analyticsv1.PoolStatsRequest{
		PoolAddress: pool,
		TimeRange:   tr,
	}

	resp, err := s.grpcServer.GetPoolStats(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(resp)
}

func parseTimeRange(s string) analyticsv1.TimeRange {
	switch s {
	case "1h":
		return analyticsv1.TimeRange_TIME_RANGE_1H
	case "24h":
		return analyticsv1.TimeRange_TIME_RANGE_24H
	case "7d":
		return analyticsv1.TimeRange_TIME_RANGE_7D
	case "30d":
		return analyticsv1.TimeRange_TIME_RANGE_30D
	default:
		return analyticsv1.TimeRange_TIME_RANGE_1H
	}
}
