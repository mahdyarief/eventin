package models

import (
	"time"

	"github.com/google/uuid"
)

// ReminderStatusItem summarizes email_jobs counts for one automatic reminder kind.
type ReminderStatusItem struct {
	Kind        string     `json:"kind"`
	Label       string     `json:"label"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	Pending     int        `json:"pending"`
	Processing  int        `json:"processing"`
	Sent        int        `json:"sent"`
	Failed      int        `json:"failed"`
}

// EventReminderStatus reports reminder scheduling state for an event.
type EventReminderStatus struct {
	EventID         uuid.UUID            `json:"event_id"`
	StartsAt        time.Time            `json:"starts_at"`
	Timezone        string               `json:"timezone"`
	ActiveAttendees int                  `json:"active_attendees"`
	Reminders       []ReminderStatusItem `json:"reminders"`
}

// ReminderSyncResult summarizes changes made when scheduling or rescheduling reminders.
type ReminderSyncResult struct {
	Inserted int                 `json:"inserted"`
	Updated  int                 `json:"updated"`
	Deleted  int                 `json:"deleted"`
	Status   EventReminderStatus `json:"status"`
}

// EventAnnouncementRequest is the payload for sending an event change announcement.
type EventAnnouncementRequest struct {
	Subject        string `json:"subject"`
	Message        string `json:"message"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

// EventAnnouncementResult summarizes queued announcement emails for active attendees.
type EventAnnouncementResult struct {
	BatchID    string `json:"batch_id"`
	Recipients int    `json:"recipients"`
	Queued     int    `json:"queued"`
	Skipped    int    `json:"skipped"`
}
