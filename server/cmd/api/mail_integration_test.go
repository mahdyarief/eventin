package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"eventin/internal/lib/emailqueue"
)

// mailOutbox keeps account emails instead of sending them.
type mailOutbox chan emailqueue.Message

func (o mailOutbox) Send(_ context.Context, msg emailqueue.Message) error {
	o <- msg
	return nil
}

// assertVerificationEmail waits for the email Authula sends in the background
// after a sign-up.
func assertVerificationEmail(t *testing.T, outbox mailOutbox, recipient string) {
	t.Helper()
	select {
	case msg := <-outbox:
		if msg.To != recipient || !strings.HasPrefix(msg.Subject, "Verifikasi email Anda") {
			t.Fatalf("verification email: to=%q subject=%q", msg.To, msg.Subject)
		}
		for _, body := range []string{msg.Text, msg.HTML} {
			if !strings.Contains(body, authBasePath+"/email-password/verify-email?token=") || strings.Contains(body, "Eventin") {
				t.Fatalf("verification email body: %s", body)
			}
		}
	case <-time.After(10 * time.Second):
		t.Fatal("no verification email was sent")
	}
}
