package emailqueue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	qrcode "github.com/skip2/go-qrcode"
)

// Job is the minimal queue record needed by Worker.
type Job struct {
	ID            uuid.UUID
	Recipient     string
	Subject       string
	Payload       json.RawMessage
	Status        string
	Attempts      int
	MaxAttempts   int
	NextAttemptAt time.Time
	LockedAt      *time.Time
	SentAt        *time.Time
	LastError     string
}

// Attachment is a binary file attached to an outgoing email.
type Attachment struct {
	Filename string
	Content  []byte
}

// Message is the provider-agnostic email payload handed to a Sender.
type Message struct {
	To          string
	Subject     string
	Text        string
	HTML        string
	Attachments []Attachment
}

// Sender delivers a rendered email message to the recipient.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// Store abstracts atomic claiming and status transitions for email jobs.
type Store interface {
	Claim(ctx context.Context, now, staleBefore time.Time, limit int) ([]Job, error)
	MarkSent(ctx context.Context, id uuid.UUID, sentAt time.Time) error
	MarkRetry(ctx context.Context, id uuid.UUID, nextAttemptAt time.Time, lastError string, now time.Time) error
	MarkFailed(ctx context.Context, id uuid.UUID, lastError string, now time.Time) error
}

// TicketAttachmentSpec identifies a QR attachment generated strictly from an
// already-issued ticket token. Retrying never issues a new token or ticket.
type TicketAttachmentSpec struct {
	Filename string `json:"filename"`
	Token    string `json:"token"`
}

// JobPayload is the JSON payload persisted in email_jobs.payload.
type JobPayload struct {
	Text        string                 `json:"text,omitempty"`
	HTML        string                 `json:"html,omitempty"`
	Attachments []TicketAttachmentSpec `json:"attachments,omitempty"`
	TicketCodes []string               `json:"ticket_codes,omitempty"`
	Scrubbed    bool                   `json:"scrubbed,omitempty"`
}

// ScrubSentPayload strips sensitive delivery contents (text, html, and QR
// attachment tokens) from a job payload after it has been sent, preserving
// non-sensitive ticket_codes metadata for delivery history compatibility.
func ScrubSentPayload(raw json.RawMessage) json.RawMessage {
	var payload JobPayload
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &payload); err != nil {
			return json.RawMessage(`{"scrubbed":true}`)
		}
	}
	scrubbed := JobPayload{
		TicketCodes: payload.TicketCodes,
		Scrubbed:    true,
	}
	out, err := json.Marshal(scrubbed)
	if err != nil {
		return json.RawMessage(`{"scrubbed":true}`)
	}
	return out
}

// WorkerOptions configures the background email queue worker loop.
type WorkerOptions struct {
	Interval   time.Duration
	BatchSize  int
	StaleAfter time.Duration
	Now        func() time.Time
	Logger     *slog.Logger
}

// Worker claims pending jobs atomically and dispatches them through Sender.
type Worker struct {
	store      Store
	sender     Sender
	interval   time.Duration
	batchSize  int
	staleAfter time.Duration
	now        func() time.Time
	logger     *slog.Logger
}

// NewWorker creates a Worker with safe defaults for interval, batch size, and clock.
func NewWorker(store Store, sender Sender, opts WorkerOptions) *Worker {
	if opts.Interval <= 0 {
		opts.Interval = 5 * time.Second
	}
	if opts.BatchSize <= 0 {
		opts.BatchSize = 10
	}
	if opts.StaleAfter <= 0 {
		opts.StaleAfter = defaultStaleAfter
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &Worker{
		store:      store,
		sender:     sender,
		interval:   opts.Interval,
		batchSize:  opts.BatchSize,
		staleAfter: opts.StaleAfter,
		now:        opts.Now,
		logger:     opts.Logger,
	}
}

// Start runs the polling loop until ctx is canceled.
func (w *Worker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		if _, err := w.RunOnce(ctx); err != nil && ctx.Err() == nil {
			w.logger.Error("email queue worker tick failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunOnce claims up to batchSize ready jobs and processes each one.
func (w *Worker) RunOnce(ctx context.Context) (int, error) {
	now := w.now()
	jobs, err := w.store.Claim(ctx, now, now.Add(-w.staleAfter), w.batchSize)
	if err != nil {
		return 0, err
	}
	for _, job := range jobs {
		w.processJob(ctx, job)
	}
	return len(jobs), nil
}

func (w *Worker) processJob(ctx context.Context, job Job) {
	msg, err := buildMessage(job)
	if err != nil {
		w.recordFailure(ctx, job, fmt.Errorf("build payload: %w", err))
		return
	}
	if err := w.sender.Send(ctx, msg); err != nil {
		w.recordFailure(ctx, job, err)
		return
	}
	if err := w.store.MarkSent(ctx, job.ID, w.now()); err != nil {
		w.logger.Error("email queue mark sent failed", "job_id", job.ID, "error", err)
	}
}

func (w *Worker) recordFailure(ctx context.Context, job Job, sendErr error) {
	now := w.now()
	errText := truncateError(sendErr.Error())
	if NextStatus(job.Attempts, job.MaxAttempts) == StatusFailed {
		if err := w.store.MarkFailed(ctx, job.ID, errText, now); err != nil {
			w.logger.Error("email queue mark failed error", "job_id", job.ID, "error", err)
		}
		return
	}
	nextAt := now.Add(RetryDelay(job.Attempts))
	if err := w.store.MarkRetry(ctx, job.ID, nextAt, errText, now); err != nil {
		w.logger.Error("email queue mark retry error", "job_id", job.ID, "error", err)
	}
}

func buildMessage(job Job) (Message, error) {
	var payload JobPayload
	if len(job.Payload) > 0 {
		if err := json.Unmarshal(job.Payload, &payload); err != nil {
			return Message{}, err
		}
	}
	msg := Message{
		To:      job.Recipient,
		Subject: job.Subject,
		Text:    payload.Text,
		HTML:    payload.HTML,
	}
	for _, spec := range payload.Attachments {
		if strings.TrimSpace(spec.Token) == "" {
			continue
		}
		png, err := qrcode.Encode(spec.Token, qrcode.Medium, 384)
		if err != nil {
			return Message{}, err
		}
		name := strings.TrimSpace(spec.Filename)
		if name == "" {
			name = "eventin.png"
		}
		msg.Attachments = append(msg.Attachments, Attachment{
			Filename: name,
			Content:  png,
		})
	}
	return msg, nil
}

func truncateError(msg string) string {
	const maxLen = 1000
	trimmed := strings.TrimSpace(msg)
	if len(trimmed) <= maxLen {
		return trimmed
	}
	return trimmed[:maxLen]
}
