// Package webhooks delivers signed event notifications to admin-registered
// HTTP endpoints. Secrets are never logged or returned in errors.
package webhooks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Timeout bounds one delivery, connection included.
const Timeout = 5 * time.Second

// maxErrorLen keeps last_error short; it holds the error text, never the secret.
const maxErrorLen = 500

// Target is an active webhook subscribed to the event, with its decrypted secret.
type Target struct {
	ID     uuid.UUID
	URL    string
	Secret string
}

// Result is the outcome of one delivery; Status is 0 when no response came.
type Result struct {
	Status int
	Error  string
}

// Store reads targets and records delivery results (repositories.WebhookRepository).
type Store interface {
	ActiveTargets(ctx context.Context, eventType string) ([]Target, error)
	RecordDelivery(ctx context.Context, id uuid.UUID, r Result) error
}

// Dispatcher sends events to every subscribed webhook.
type Dispatcher struct {
	Store  Store
	Client *http.Client
	Logger *slog.Logger
}

// New builds a Dispatcher whose client refuses private addresses at dial time
// and never follows redirects.
func New(store Store, logger *slog.Logger) *Dispatcher {
	dialer := &net.Dialer{Timeout: Timeout, Control: safeDialControl}
	transport := &http.Transport{DialContext: dialer.DialContext, Proxy: nil, TLSHandshakeTimeout: Timeout}
	client := &http.Client{
		Timeout:       Timeout,
		Transport:     transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return &Dispatcher{Store: store, Client: client, Logger: logger}
}

// envelope is the JSON body every webhook receives.
type envelope struct {
	ID        string    `json:"id"`
	Event     string    `json:"event"`
	CreatedAt time.Time `json:"created_at"`
	Data      any       `json:"data"`
}

// Dispatch delivers eventType with payload to every active subscribed
// webhook in parallel and waits for them. Run it in a goroutine when the
// caller must not wait; failures are recorded per webhook, not returned.
func (d *Dispatcher) Dispatch(ctx context.Context, eventType string, payload any) error {
	targets, err := d.Store.ActiveTargets(ctx, eventType)
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	for _, t := range targets {
		wg.Go(func() { d.deliver(ctx, eventType, payload, t) })
	}
	wg.Wait()
	return nil
}

func (d *Dispatcher) deliver(ctx context.Context, eventType string, payload any, t Target) {
	result := d.send(ctx, eventType, payload, t)
	if err := d.Store.RecordDelivery(context.WithoutCancel(ctx), t.ID, result); err != nil && d.Logger != nil {
		d.Logger.Error("webhook: record delivery", "webhook_id", t.ID, "error", err)
	}
}

func (d *Dispatcher) send(ctx context.Context, eventType string, payload any, t Target) Result {
	delivery, err := uuid.NewV7()
	if err != nil {
		return Result{Error: err.Error()}
	}
	body, err := json.Marshal(envelope{ID: delivery.String(), Event: eventType, CreatedAt: time.Now().UTC(), Data: payload})
	if err != nil {
		return Result{Error: fmt.Sprintf("encode payload: %v", err)}
	}
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.URL, bytes.NewReader(body))
	if err != nil {
		return Result{Error: "invalid url"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Eventin-Webhook/1")
	req.Header.Set(HeaderEvent, eventType)
	req.Header.Set(HeaderDelivery, delivery.String())
	req.Header.Set(HeaderSignature, Sign(t.Secret, body))
	resp, err := d.Client.Do(req)
	if err != nil {
		return Result{Error: truncate(err.Error())}
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return Result{Status: resp.StatusCode, Error: fmt.Sprintf("unexpected status %d", resp.StatusCode)}
	}
	return Result{Status: resp.StatusCode}
}

func truncate(s string) string {
	if len(s) <= maxErrorLen {
		return s
	}
	return s[:maxErrorLen]
}
