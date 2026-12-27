package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	ScanStatusAccepted         = "accepted"
	ScanStatusAlreadyCheckedIn = "already_checked_in"
	ScanStatusDenied           = "denied"
	ScanStatusWrongSession     = "wrong_session"
	ScanStatusWrongEvent       = "wrong_event"
	ScanStatusRevoked          = "revoked"

	ScanMethodQR     = "qr"
	ScanMethodCode   = "code"
	ScanMethodSearch = "search"
)

type EventStaffAssignment struct {
	UserID               uuid.UUID  `json:"user_id"`
	Email                string     `json:"email"`
	Role                 string     `json:"role"`
	AssignedGate         string     `json:"assigned_gate"`
	AssignedSessionID    *uuid.UUID `json:"assigned_session_id,omitempty"`
	AssignedSessionTitle string     `json:"assigned_session_title,omitempty"`
}

type ScanLog struct {
	ID             uuid.UUID  `json:"id"`
	EventID        uuid.UUID  `json:"event_id"`
	TicketID       *uuid.UUID `json:"ticket_id,omitempty"`
	RegistrationID *uuid.UUID `json:"registration_id,omitempty"`
	SessionID      *uuid.UUID `json:"session_id,omitempty"`
	SessionTitle   string     `json:"session_title,omitempty"`
	ScannedBy      uuid.UUID  `json:"scanned_by"`
	ScannedByEmail string     `json:"scanned_by_email"`
	ScannedAt      time.Time  `json:"scanned_at"`
	Gate           string     `json:"gate"`
	Method         string     `json:"method"`
	Status         string     `json:"status"`
	Message        string     `json:"message,omitempty"`
	AttendeeName   string     `json:"attendee_name,omitempty"`
}

type ScanLogFilter struct {
	EventID   uuid.UUID
	ScannedBy *uuid.UUID
	Status    string
	Gate      string
	SessionID *uuid.UUID
	Limit     int
	Offset    int
}

type ScanLogList struct {
	Items  []ScanLog `json:"items"`
	Total  int       `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}
