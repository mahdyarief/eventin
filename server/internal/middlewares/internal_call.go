package middlewares

import (
	"github.com/gofiber/fiber/v3"
	"github.com/valyala/fasthttp"
)

type internalCallKey struct{}

// MarkInternalCall marks an in-process fasthttp request context created by
// server code (such as MCP tool calls routed back through Fiber). Using an
// unexported struct key prevents external HTTP clients from spoofing it.
func MarkInternalCall(ctx *fasthttp.RequestCtx) {
	ctx.SetUserValue(internalCallKey{}, true)
}

func isInternalCall(c fiber.Ctx) bool {
	marked, ok := c.RequestCtx().UserValue(internalCallKey{}).(bool)
	return ok && marked
}
