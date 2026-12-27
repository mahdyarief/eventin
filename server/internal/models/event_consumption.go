package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	MinConsumptionPortions = 1
	MaxConsumptionPortions = 20
	MaxConsumptionNoteLen  = 300

	ConsumptionSourceDefault   = "default"
	ConsumptionSourceFormField = "form_field"
)

type ConsumptionSessionStat struct {
	SessionID           *uuid.UUID `json:"session_id"`
	Title               string     `json:"title"`
	ActiveRegistrations int        `json:"active_registrations"`
	ActiveRecipients    int        `json:"active_recipients"`
	TotalPortions       int        `json:"total_portions"`
	CancelledPortions   int        `json:"cancelled_portions"`
}

type ConsumptionAreaStat struct {
	Area                string `json:"area"`
	ActiveRegistrations int    `json:"active_registrations"`
	ActiveRecipients    int    `json:"active_recipients"`
	TotalPortions       int    `json:"total_portions"`
	CancelledPortions   int    `json:"cancelled_portions"`
}

type EventConsumptionSummary struct {
	EventID                uuid.UUID                `json:"event_id"`
	Enabled                bool                     `json:"enabled"`
	PortionsPerPerson      int                      `json:"portions_per_person"`
	FieldKey               string                   `json:"field_key,omitempty"`
	Note                   string                   `json:"note,omitempty"`
	Source                 string                   `json:"source"`
	ActiveRegistrations    int                      `json:"active_registrations"`
	FamilyRegistrations    int                      `json:"family_registrations"`
	ActiveRecipients       int                      `json:"active_recipients"`
	TotalPortions          int                      `json:"total_portions"`
	CancelledRegistrations int                      `json:"cancelled_registrations"`
	CancelledRecipients    int                      `json:"cancelled_recipients"`
	CancelledPortions      int                      `json:"cancelled_portions"`
	PendingRegistrations   int                      `json:"pending_registrations"`
	BySession              []ConsumptionSessionStat `json:"by_session"`
	ByArea                 []ConsumptionAreaStat    `json:"by_area"`
	GeneratedAt            time.Time                `json:"generated_at"`
}
