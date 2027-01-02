package middlewares

import (
	"slices"
	"time"

	"eventin/internal/lib"
	"eventin/internal/lib/apperr"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

func RateLimit(max int, exemptLoopback bool, exemptIPs []string) fiber.Handler {
	return limiter.New(limiter.Config{
		Next: func(c fiber.Ctx) bool {
			return isInternalCall(c) || slices.Contains(exemptIPs, c.IP()) || (exemptLoopback && c.IP() == "127.0.0.1")
		},
		Max:        max,
		Expiration: time.Minute,
		LimitReached: func(c fiber.Ctx) error {
			return apperr.ErrTooManyRequests
		},
	})
}

// ScanRateLimit runs after authorization so gates sharing one network do not share a budget.
func ScanRateLimit() fiber.Handler {
	return limiter.New(limiter.Config{
		Max: 120, Expiration: time.Minute,
		KeyGenerator: func(c fiber.Ctx) string {
			user, _ := lib.ContextGetUID(c)
			return user.String() + ":" + c.Params("id")
		},
		LimitReached: func(c fiber.Ctx) error { return apperr.ErrTooManyRequests },
	})
}

// PageViewRateLimit limits public page view recording per IP and event slug.
func PageViewRateLimit(exemptLoopback bool, exemptIPs []string) fiber.Handler {
	return limiter.New(limiter.Config{
		Next: func(c fiber.Ctx) bool {
			return slices.Contains(exemptIPs, c.IP()) || (exemptLoopback && c.IP() == "127.0.0.1")
		},
		Max:        20,
		Expiration: time.Minute,
		KeyGenerator: func(c fiber.Ctx) string {
			return c.IP() + ":" + c.Params("slug")
		},
		LimitReached: func(c fiber.Ctx) error { return apperr.ErrTooManyRequests },
	})
}

// APIKeyRateLimit limits requests authenticated by an API key, keyed by the
// key's id. Requests without an authenticated API key are skipped so session
// users are never throttled by key budgets.
func APIKeyRateLimit(max int, window time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Next: func(c fiber.Ctx) bool {
			_, ok := APIKeyID(c)
			return !ok
		},
		Max:        max,
		Expiration: window,
		KeyGenerator: func(c fiber.Ctx) string {
			id, _ := APIKeyID(c)
			return id.String()
		},
		LimitReached: func(c fiber.Ctx) error { return apperr.ErrTooManyRequests },
	})
}

// TicketRecoveryRateLimit limits public ticket recovery requests per IP and event slug.
func TicketRecoveryRateLimit(exemptLoopback bool, exemptIPs []string) fiber.Handler {
	return limiter.New(limiter.Config{
		Next: func(c fiber.Ctx) bool {
			return slices.Contains(exemptIPs, c.IP()) || (exemptLoopback && c.IP() == "127.0.0.1")
		},
		Max:        5,
		Expiration: time.Minute,
		KeyGenerator: func(c fiber.Ctx) string {
			return c.IP() + ":" + c.Params("slug")
		},
		LimitReached: func(c fiber.Ctx) error { return apperr.ErrTooManyRequests },
	})
}
