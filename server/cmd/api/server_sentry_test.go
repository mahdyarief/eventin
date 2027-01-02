package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
	sentryfiber "github.com/gofiber/contrib/v3/sentry"
	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib/apikey"
	"eventin/internal/middlewares"
)

type captureTransport struct {
	mu     sync.Mutex
	events []*sentry.Event
}

func (ct *captureTransport) Configure(sentry.ClientOptions) {}

func (ct *captureTransport) SendEvent(event *sentry.Event) {
	ct.mu.Lock()
	defer ct.mu.Unlock()
	ct.events = append(ct.events, event)
}

func (ct *captureTransport) Flush(time.Duration) bool { return true }

func (ct *captureTransport) FlushWithContext(context.Context) bool { return true }

func (ct *captureTransport) Close() {}

func (ct *captureTransport) last() *sentry.Event {
	ct.mu.Lock()
	defer ct.mu.Unlock()
	if len(ct.events) == 0 {
		return nil
	}
	return ct.events[len(ct.events)-1]
}

func TestScrubSentryEventRemovesAPIKey(t *testing.T) {
	generated, err := apikey.Generate()
	if err != nil {
		t.Fatal(err)
	}
	raw := generated.Raw

	event := &sentry.Event{
		Message: "failed with key " + raw,
		Request: &sentry.Request{
			URL:         "https://example.test/api?k=" + raw,
			QueryString: "k=" + raw,
			Cookies:     "c=" + raw,
			Data:        `{"key":"` + raw + `"}`,
			Headers: map[string]string{
				"x-api-key":    raw,
				"Content-Type": "application/json",
				"X-Custom":     "echo " + raw,
			},
		},
		Exception: []sentry.Exception{{Value: "bad key " + raw}},
		Contexts: map[string]sentry.Context{
			"request_meta": {
				"X-API-Key": raw,
				"detail":    "seen " + raw,
			},
		},
		Breadcrumbs: []*sentry.Breadcrumb{
			{
				Message: "sent " + raw,
				Data:    map[string]any{"x-api-key": raw, "note": raw},
			},
		},
	}

	got := scrubSentryEvent(event, nil)
	if _, ok := got.Request.Headers["x-api-key"]; ok {
		t.Fatal("x-api-key header was not removed")
	}
	if got.Request.Headers["Content-Type"] != "application/json" {
		t.Fatalf("unrelated header changed: %q", got.Request.Headers["Content-Type"])
	}
	payload, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), raw) {
		t.Fatalf("scrubbed Sentry event still contains raw key: %s", payload)
	}
}

func TestSentryMiddlewareDoesNotLeakAPIKey(t *testing.T) {
	generated, err := apikey.Generate()
	if err != nil {
		t.Fatal(err)
	}
	raw := generated.Raw

	transport := &captureTransport{}
	opts := sentryClientOptions("https://public@example.invalid/1", "test", transport)
	if opts.BeforeSend == nil {
		t.Fatal("sentryClientOptions must install BeforeSend")
	}
	if err := sentry.Init(opts); err != nil {
		t.Fatal(err)
	}

	app := fiber.New()
	app.Use(sentryfiber.New(sentryfiber.Config{
		Repanic:         false,
		WaitForDelivery: true,
		Timeout:         2 * time.Second,
	}))
	app.Get("/boom", func(c fiber.Ctx) error {
		hub := sentryfiber.GetHubFromContext(c)
		if hub == nil {
			t.Error("expected Sentry hub in context")
			return c.SendStatus(fiber.StatusInternalServerError)
		}
		hub.CaptureException(errors.New("handler failed with " + raw))
		return c.SendStatus(fiber.StatusInternalServerError)
	})

	req := httptest.NewRequest(http.MethodGet, "/boom?echo="+raw, nil)
	req.Header.Set(middlewares.HeaderAPIKey, raw)
	req.Header.Set("X-Debug-Echo", raw)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	ev := transport.last()
	if ev == nil || ev.Request == nil {
		t.Fatalf("expected captured Sentry event with Request, got %+v", ev)
	}
	for k := range ev.Request.Headers {
		if strings.EqualFold(k, middlewares.HeaderAPIKey) {
			t.Fatalf("captured Sentry event leaked %s header", k)
		}
	}
	payload, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), raw) {
		t.Fatalf("captured Sentry event leaked raw key: %s", payload)
	}
}
