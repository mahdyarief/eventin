package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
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
	if key != "" {
		fctx.Request.Header.Set(middlewares.HeaderAPIKey, key)
	}
	fctx.Request.Header.Set(lib.HeaderRequestID, uuid.NewString())

	contentType, payload, err := encodeBody(body)
	if err != nil {
		return 0, nil, "", err
	}
	fctx.Request.Header.SetContentType(contentType)
	fctx.Request.SetBody(payload)

	middlewares.MarkInternalCall(&fctx)
	f.app.Handler()(&fctx)

	retryAfter := string(fctx.Response.Header.Peek(fiber.HeaderRetryAfter))
	return fctx.Response.StatusCode(), bytes.Clone(fctx.Response.Body()), retryAfter, nil
}

func encodeBody(body any) (contentType string, payload []byte, err error) {
	file, isFile := body.(FileUpload)
	if isFile {
		return encodeFile(file)
	}
	if body == nil {
		return fiber.MIMEApplicationJSON, nil, nil
	}
	payload, err = json.Marshal(body)
	if err != nil {
		return "", nil, fmt.Errorf("marshal request body: %w", err)
	}
	return fiber.MIMEApplicationJSON, payload, nil
}

func encodeFile(file FileUpload) (contentType string, payload []byte, err error) {
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", "upload")
	if err != nil {
		return "", nil, fmt.Errorf("create file part: %w", err)
	}
	if _, err := part.Write(file); err != nil {
		return "", nil, fmt.Errorf("write file part: %w", err)
	}
	if err := form.Close(); err != nil {
		return "", nil, fmt.Errorf("close multipart body: %w", err)
	}
	return form.FormDataContentType(), buf.Bytes(), nil
}
