package mcpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib"
	"eventin/internal/mcpserver"
	"eventin/internal/middlewares"
)

func TestFiberCallerSetsHeadersBodyAndCopiesResponse(t *testing.T) {
	app := fiber.New()
	caller := mcpserver.NewFiberCaller(app, "acara.example.test")

	// Register the route after NewFiberCaller to verify app.Handler() is
	// resolved at call time rather than construction time.
	app.Post("/api/v1/echo", middlewares.RateLimit(1, false, nil), func(c fiber.Ctx) error {
		return c.Status(http.StatusCreated).JSON(fiber.Map{
			"method":       c.Method(),
			"path":         c.Path(),
			"host":         c.Host(),
			"content_type": c.Get(fiber.HeaderContentType),
			"api_key":      c.Get(middlewares.HeaderAPIKey),
			"request_id":   c.Get(lib.HeaderRequestID),
			"body":         string(c.Body()),
		})
	})

	var firstBody []byte
	for i := range 3 {
		status, resp, err := caller.Call(context.Background(), "evk_synth_key", http.MethodPost, "/api/v1/echo", map[string]string{"n": "ok"})
		if err != nil {
			t.Fatalf("call %d error: %v", i+1, err)
		}
		if status != http.StatusCreated {
			t.Fatalf("call %d status = %d, want 201", i+1, status)
		}
		var got map[string]string
		if err := json.Unmarshal(resp, &got); err != nil {
			t.Fatalf("call %d invalid JSON %q: %v", i+1, resp, err)
		}
		if got["method"] != http.MethodPost || got["path"] != "/api/v1/echo" {
			t.Fatalf("unexpected method/path: %+v", got)
		}
		if got["host"] != "acara.example.test" {
			t.Fatalf("host = %q, want acara.example.test", got["host"])
		}
		if got["content_type"] != "application/json" {
			t.Fatalf("content_type = %q, want application/json", got["content_type"])
		}
		if got["api_key"] != "evk_synth_key" {
			t.Fatalf("api_key = %q, want evk_synth_key", got["api_key"])
		}
		if got["request_id"] == "" {
			t.Fatal("expected non-empty X-Request-ID")
		}
		if got["body"] != `{"n":"ok"}` {
			t.Fatalf("body = %q, want {\"n\":\"ok\"}", got["body"])
		}
		if i == 0 {
			firstBody = resp
		}
	}

	// Ensure the copied response slice stays valid after subsequent calls.
	var first map[string]string
	if err := json.Unmarshal(firstBody, &first); err != nil {
		t.Fatalf("first response buffer mutated: %v", err)
	}
}

func TestFiberCallerHonorsCanceledContextAndMarshalError(t *testing.T) {
	app := fiber.New(fiber.Config{StreamRequestBody: true})
	caller := mcpserver.NewFiberCaller(app, "")
	app.Get("/never", func(c fiber.Ctx) error {
		t.Fatal("handler should not be called for canceled context")
		return io.EOF
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := caller.Call(ctx, "", http.MethodGet, "/never", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context err = %v, want context.Canceled", err)
	}

	if _, _, err := caller.Call(context.Background(), "", http.MethodPost, "/never", make(chan int)); err == nil {
		t.Fatal("expected marshal error for channel body")
	}
}
