package emailqueue

import "time"

const (
	// DefaultMaxAttempts matches the database default for email_jobs.max_attempts.
	DefaultMaxAttempts = 5
	baseBackoff        = 15 * time.Second
	maxBackoff         = time.Hour
	defaultStaleAfter  = 5 * time.Minute
)

// Job status constants matching the email_jobs.status CHECK constraint.
const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusSent       = "sent"
	StatusFailed     = "failed"
)

// Email job kinds matching the email_jobs.kind CHECK constraint.
const (
	KindTicket        = "ticket"
	KindFamilyTickets = "family_tickets"
	KindRecovery      = "recovery"
	KindWaitlistOffer = "waitlist_offer"
	KindRejection     = "rejection"
	KindGeneric       = "generic"
	KindReminderH1    = "reminder_h1"
	KindReminderSoon  = "reminder_soon"
	KindAnnouncement  = "announcement"
)

// RetryDelay computes exponential backoff delay after attempt (1-indexed),
// capped at maxBackoff: 15s, 30s, 1m, 2m, 4m, ... <= 1h.
func RetryDelay(attempt int) time.Duration {
	if attempt <= 1 {
		return baseBackoff
	}
	delay := baseBackoff
	for i := 1; i < attempt; i++ {
		if delay >= maxBackoff/2 {
			return maxBackoff
		}
		delay *= 2
	}
	return delay
}

// NextStatus returns "failed" once attempts reaches maxAttempts, otherwise "pending".
func NextStatus(attempts, maxAttempts int) string {
	if maxAttempts <= 0 {
		maxAttempts = DefaultMaxAttempts
	}
	if attempts >= maxAttempts {
		return StatusFailed
	}
	return StatusPending
}
