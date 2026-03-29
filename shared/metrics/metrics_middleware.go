package metrics

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

// FiberMiddleware records HTTP request metrics for Fiber applications.
func FiberMiddleware(serviceName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Execute the next middleware/handler
		err := c.Next()

		// After the request has been handled, record metrics
		status := c.Response().StatusCode()
		method := c.Method()
		path := c.Route().Path // Get the matched route path, e.g., /api/v1/register
		RecordHTTPRequest(serviceName, method, path, strconv.Itoa(status), time.Since(start))

		return err
	}
}


