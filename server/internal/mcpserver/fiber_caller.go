package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/valyala/fasthttp"

	"eventin/internal/lib"
	"eventin/internal/middlewares"
)

// FiberCaller dispatches MCP tool requests directly through the in-process
// Fiber app so every tool reuses the exact REST handlers, auth, and error format.
type FiberCaller struct {
	app  *fiber.App
	host string
}

// NewFiberCaller constructs a Caller targeting app with the given Host header.
// The handler function is fetched per call because routes may be registered
// after the caller is constructed.
func NewFiberCaller(app *fiber.App, host string) *FiberCaller {
	host = strings.TrimSpace(host)
	if host == "" {
		host = "localhost"
	}
	return &FiberCaller{app: app, host: host}
}

// Call runs one REST request as an internal call carrying key and returns a
// copied response body.
func (f *FiberCaller) Call(ctx context.Context, key, method, path string, body any) (int, []byte, error) {
	status, resp, _, err := f.CallWithRetryAfter(ctx, key, method, path, body)
	return status, resp, err
}

// CallWithRetryAfter runs one REST request as an internal call carrying key
// and returns a copied response body together with the Retry-After header.
func (f *FiberCaller) CallWithRetryAfter(ctx context.Context, key, method, path string, body any) (int, []byte, string, error) {
	if err := ctx.Err(); err != nil {
		return 0, nil, "", err
	}

	var fctx fasthttp.RequestCtx
	fctx.Request.Header.SetMethod(method)
	fctx.Request.SetRequestURI(path)
	fctx.Request.Header.SetHost(f.host)
	fctx.Request.URI().SetHost(f.host)
	fctx.Request.Header.SetContentType("application/json")
	if key != "" {
		fctx.Request.Header.Set(middlewares.HeaderAPIKey, key)
	}
	fctx.Request.Header.Set(lib.HeaderRequestID, uuid.NewString())

	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return 0, nil, "", fmt.Errorf("marshal request body: %w", err)
		}
		fctx.Request.SetBody(payload)
	}

	middlewares.MarkInternalCall(&fctx)
	f.app.Handler()(&fctx)

	retryAfter := string(fctx.Response.Header.Peek(fiber.HeaderRetryAfter))
	return fctx.Response.StatusCode(), bytes.Clone(fctx.Response.Body()), retryAfter, nil
}
