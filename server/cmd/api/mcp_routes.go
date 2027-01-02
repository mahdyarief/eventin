package main

import (
	"bytes"
	"net/url"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"

	"eventin/internal/app"
	"eventin/internal/config"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/buildinfo"
	"eventin/internal/mcpserver"
	"eventin/internal/middlewares"
)

const (
	mcpIPRateLimit  = 120
	mcpKeyRateLimit = 60
)

var utf8BOM = []byte{0xef, 0xbb, 0xbf}

func registerMCPRoutes(r *fiber.App, app *app.Application, m *middlewares.Middlewares) {
	exemptLoopback := app.Config.App.Env == config.EnvDevelopment
	exemptIPs := splitCSV(app.Config.App.RateLimitExemptIPs)
	publicURL := app.Config.TicketOrigin()
	caller := mcpserver.NewFiberCaller(r, hostFromOrigin(publicURL))
	opts := mcpserver.Options{
		Version:    buildinfo.Version,
		PublicURL:  publicURL,
		Storefront: true,
	}

	r.All("/mcp",
		middlewares.RateLimit(mcpIPRateLimit, exemptLoopback, exemptIPs), // slow key guessing
		m.RequireAPIKey(),
		middlewares.APIKeyRateLimit(mcpKeyRateLimit, time.Minute),
		noStore,
		rejectJSONRPCBatch,
		adaptor.HTTPHandler(mcpserver.New(caller, opts)),
	)
}

func noStore(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Next()
}

// rejectJSONRPCBatch blocks JSON-RPC array payloads so a single HTTP request
// cannot fan out into thousands of internal tool calls behind the per-key
// limiter. It reads BodyRaw so spoofed Content-Encoding headers cannot hide a
// plain array from the check while the SDK still parses the raw body.
func rejectJSONRPCBatch(c fiber.Ctx) error {
	if c.Method() != fiber.MethodPost {
		return c.Next()
	}
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(c.BodyRaw()), utf8BOM))
	if len(trimmed) > 0 && trimmed[0] == '[' {
		return apperr.New(apperr.KindBadRequest, "Batch JSON-RPC tidak didukung di /mcp.")
	}
	return c.Next()
}

func hostFromOrigin(origin string) string {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return "localhost"
	}
	return u.Host
}
