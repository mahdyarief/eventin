package lib

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

// HeaderRequestID is the HTTP header used to correlate requests across logs and clients.
const HeaderRequestID = "X-Request-ID"

// RequestID returns the correlation ID attached to the current request.
func RequestID(c fiber.Ctx) string {
	if id := requestid.FromContext(c); id != "" {
		return id
	}
	if id := c.GetRespHeader(HeaderRequestID); id != "" {
		return id
	}
	return c.Get(HeaderRequestID)
}
