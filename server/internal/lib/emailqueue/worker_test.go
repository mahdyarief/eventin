package emailqueue

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	jobs map[uuid.UUID]*Job
}

func newFakeStore(jobs ...Job) *fakeStore {
	m := make(map[uuid.UUID]*Job, len(jobs))
	for i := range jobs {
		cp := jobs[i]
		m[cp.ID] = &cp
	}
	return &fakeStore{jobs: m}
}

func (s *fakeStore) Claim(_ context.Context, now, staleBefore time.Time, limit int) ([]Job, error) {
	var claimed []Job
	for _, j := range s.jobs {
		readyPending := j.Status == StatusPending && !j.NextAttemptAt.After(now)
		staleProc := j.Status == StatusProcessing && j.LockedAt != nil && j.LockedAt.Before(staleBefore)
		if !readyPending && !staleProc {
			continue
		}
		j.Status = StatusProcessing
		j.Attempts++
		t := now
		j.LockedAt = &t
		claimed = append(claimed, *j)
		if len(claimed) >= limit {
			break
		}
	}
	return claimed, nil
}

func (s *fakeStore) MarkSent(_ context.Context, id uuid.UUID, sentAt time.Time) error {
	j := s.jobs[id]
	j.Status = StatusSent
	t := sentAt
	j.SentAt = &t
	j.LockedAt = nil
	j.LastError = ""
	j.Payload = ScrubSentPayload(j.Payload)
	return nil
}

func (s *fakeStore) MarkRetry(_ context.Context, id uuid.UUID, nextAttemptAt time.Time, lastError string, _ time.Time) error {
	j := s.jobs[id]
	j.Status = StatusPending
	j.NextAttemptAt = nextAttemptAt
	j.LockedAt = nil
	j.LastError = lastError
	return nil
}

func (s *fakeStore) MarkFailed(_ context.Context, id uuid.UUID, lastError string, _ time.Time) error {
	j := s.jobs[id]
	j.Status = StatusFailed
	j.LockedAt = nil
	j.LastError = lastError
	return nil
}

func (s *fakeStore) manualRetry(id uuid.UUID, now time.Time) {
	j := s.jobs[id]
	j.Status = StatusPending
	j.Attempts = 0
	j.NextAttemptAt = now
	j.LockedAt = nil
	j.LastError = ""
}

type fakeSender struct {
	failRemaining int
	sentMessages  []Message
}

func (s *fakeSender) Send(_ context.Context, msg Message) error {
	if s.failRemaining > 0 {
		s.failRemaining--
		return errors.New("smtp temporary outage")
	}
	s.sentMessages = append(s.sentMessages, msg)
	return nil
}

func TestRetryDelayExponentialBackoff(t *testing.T) {
	cases := []struct {
		attempt int
		want    time.Duration
	}{
		{0, 15 * time.Second},
		{1, 15 * time.Second},
		{2, 30 * time.Second},
		{3, 1 * time.Minute},
		{4, 2 * time.Minute},
		{5, 4 * time.Minute},
		{20, time.Hour},
	}
	for _, tc := range cases {
		if got := RetryDelay(tc.attempt); got != tc.want {
			t.Fatalf("RetryDelay(%d) = %v, want %v", tc.attempt, got, tc.want)
		}
	}
}

func TestWorkerFailBackoffRecoverWithoutDuplicateTicket(t *testing.T) {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	jobID := uuid.New()
	const ticketToken = "tok-fixed-existing-ticket-123"
	const ticketCode = "EVTN-SAME-CODE"

	rawPayload, err := json.Marshal(JobPayload{
		Text:        "Tiket Anda: " + ticketCode,
		HTML:        "<p>Tiket Anda: <code>" + ticketCode + "</code></p>",
		Attachments: []TicketAttachmentSpec{{Filename: "eventin.png", Token: ticketToken}},
		TicketCodes: []string{ticketCode},
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	store := newFakeStore(Job{
		ID:            jobID,
		Recipient:     "jamaah@example.com",
		Subject:       "Tiket Kajian",
		Payload:       rawPayload,
		Status:        StatusPending,
		Attempts:      0,
		MaxAttempts:   2,
		NextAttemptAt: now,
	})
	// Fail twice (exhausts max_attempts), then recover after manual retry.
	sender := &fakeSender{failRemaining: 2}
	worker := NewWorker(store, sender, WorkerOptions{
		BatchSize: 5,
		Now:       func() time.Time { return now },
	})

	// Attempt 1: fails -> pending with 15s backoff.
	count, err := worker.RunOnce(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("tick 1: count=%d err=%v, want 1, nil", count, err)
	}
	job := store.jobs[jobID]
	if job.Status != StatusPending || job.Attempts != 1 {
		t.Fatalf("after fail 1: status=%s attempts=%d, want pending, 1", job.Status, job.Attempts)
	}
	if !job.NextAttemptAt.Equal(now.Add(15 * time.Second)) {
		t.Fatalf("after fail 1: next_attempt_at=%v, want %v", job.NextAttemptAt, now.Add(15*time.Second))
	}

	// Before backoff elapses, worker must not re-claim the job.
	count, err = worker.RunOnce(context.Background())
	if err != nil || count != 0 {
		t.Fatalf("before backoff: count=%d err=%v, want 0, nil", count, err)
	}

	// Advance clock past backoff -> Attempt 2 fails -> status=failed.
	now = now.Add(15 * time.Second)
	count, err = worker.RunOnce(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("tick 2: count=%d err=%v, want 1, nil", count, err)
	}
	job = store.jobs[jobID]
	if job.Status != StatusFailed || job.Attempts != 2 || job.LastError == "" {
		t.Fatalf("after fail 2: status=%s attempts=%d err=%q", job.Status, job.Attempts, job.LastError)
	}

	// Manual retry resets status/attempts without modifying ticket payload.
	now = now.Add(5 * time.Minute)
	store.manualRetry(jobID, now)
	if !bytes.Equal(store.jobs[jobID].Payload, rawPayload) {
		t.Fatalf("manual retry mutated job payload")
	}

	// Attempt after recovery succeeds using the exact same ticket token & code.
	count, err = worker.RunOnce(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("tick 3: count=%d err=%v, want 1, nil", count, err)
	}
	job = store.jobs[jobID]
	if job.Status != StatusSent || job.SentAt == nil || job.LastError != "" {
		t.Fatalf("after recovery: status=%s sent_at=%v err=%q", job.Status, job.SentAt, job.LastError)
	}
	if len(store.jobs) != 1 {
		t.Fatalf("expected exactly 1 job (no duplicate tickets/jobs), got %d", len(store.jobs))
	}
	if len(sender.sentMessages) != 1 {
		t.Fatalf("expected exactly 1 delivered message, got %d", len(sender.sentMessages))
	}
	msg := sender.sentMessages[0]
	if len(msg.Attachments) != 1 || len(msg.Attachments[0].Content) == 0 {
		t.Fatalf("expected QR PNG attachment regenerated from stored token")
	}
	if !bytes.Contains(msg.Attachments[0].Content, []byte("\x89PNG")) {
		t.Fatalf("expected attachment to be a valid PNG header")
	}
	if bytes.Contains(job.Payload, []byte(ticketToken)) {
		t.Fatalf("expected ticket token to be scrubbed from payload after sent, got %s", job.Payload)
	}
	if bytes.Contains(job.Payload, []byte(ticketCode)) || bytes.Contains(job.Payload, []byte("ticket_codes")) {
		t.Fatalf("expected ticket_codes to be scrubbed from payload after sent, got %s", job.Payload)
	}
	var scrubbed JobPayload
	if err := json.Unmarshal(job.Payload, &scrubbed); err != nil {
		t.Fatalf("unmarshal scrubbed payload: %v", err)
	}
	if !scrubbed.Scrubbed || scrubbed.Text != "" || scrubbed.HTML != "" || len(scrubbed.Attachments) != 0 || len(scrubbed.TicketCodes) != 0 {
		t.Fatalf("unexpected scrubbed payload: %+v", scrubbed)
	}
}

func TestScrubSentPayloadRemovesRecoveryLinkAndHandlesInvalidJSON(t *testing.T) {
	recoveryRaw, err := json.Marshal(JobPayload{
		Text:        "Buka https://eventin.example/e/kajian#recover=secret-token-xyz",
		HTML:        `<p><a href="https://eventin.example/e/kajian#recover=secret-token-xyz">Ganti</a></p>`,
		TicketCodes: []string{"EVTN-LEGACY-CODE"},
	})
	if err != nil {
		t.Fatalf("marshal recovery payload: %v", err)
	}
	got := ScrubSentPayload(recoveryRaw)
	if bytes.Contains(got, []byte("secret-token-xyz")) || bytes.Contains(got, []byte("recover=")) || bytes.Contains(got, []byte("EVTN-LEGACY-CODE")) {
		t.Fatalf("expected recovery token/link and legacy ticket_codes to be removed, got %s", got)
	}
	var obj map[string]any
	if err := json.Unmarshal(got, &obj); err != nil {
		t.Fatalf("unmarshal scrubbed recovery: %v", err)
	}
	if obj["scrubbed"] != true {
		t.Fatalf("expected scrubbed=true, got %v", obj)
	}
	if _, ok := obj["text"]; ok {
		t.Fatalf("expected text key omitted, got %v", obj)
	}
	if _, ok := obj["html"]; ok {
		t.Fatalf("expected html key omitted, got %v", obj)
	}
	if _, ok := obj["attachments"]; ok {
		t.Fatalf("expected attachments key omitted, got %v", obj)
	}
	if _, ok := obj["ticket_codes"]; ok {
		t.Fatalf("expected ticket_codes key omitted, got %v", obj)
	}

	invalid := ScrubSentPayload(json.RawMessage(`"not-an-object"`))
	if string(invalid) != `{"scrubbed":true}` {
		t.Fatalf("expected fallback scrubbed object for invalid JSON, got %s", invalid)
	}
}
