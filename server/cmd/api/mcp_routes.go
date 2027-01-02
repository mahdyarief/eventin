package main

import (
	"net/url"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"

	"eventin/internal/app"
	"eventin/internal/config"
	"eventin/internal/lib/buildinfo"
	"eventin/internal/mcpserver"
	"eventin/internal/middlewares"
)

const (
	mcpIPRateLimit  = 120
	mcpKeyRateLimit = 60
)

func registerMCPRoutes(r *fiber.App, app *app.Application, m *middlewares.Middlewares) {
	exemptLoopback := app.Config.App.Env == config.EnvDevelopment
	exemptIPs := splitCSV(app.Config.App.RateLimitExemptIPs)
	publicURL := app.Config.TicketOrigin()
	caller := mcpserver.NewFiberCaller(r, hostFromOrigin(publicURL))
	opts := mcpserver.Options{
		Version:   buildinfo.Version,
		PublicURL: publicURL,
	}

	r.All("/mcp",
		middlewares.RateLimit(mcpIPRateLimit, exemptLoopback, exemptIPs), // slow key guessing
		m.RequireAPIKey(),
		middlewares.APIKeyRateLimit(mcpKeyRateLimit, time.Minute),
		noStore,
		adaptor.HTTPHandler(mcpserver.New(caller, opts)),
	)
}

func noStore(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Next()
}

func hostFromOrigin(origin string) string {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return "localhost"
	}
	return u.Host
}
