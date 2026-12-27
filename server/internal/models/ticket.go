package models

import (
	"time"

	"github.com/google/uuid"
)

type Ticket struct {
	QR           string     `json:"qr"`
	Name         string     `json:"name"`
	Code         string     `json:"code"`
	Token        string     `json:"token"`
	SessionID    *uuid.UUID `json:"session_id,omitempty"`
	SessionTitle string     `json:"session_title,omitempty"`
	Area         string     `json:"area,omitempty"`
	Gate         string     `json:"gate,omitempty"`
	Event        Event      `json:"event"`
	EmailSent    bool       `json:"email_sent"`
}

// MemberTicket omits the secrets that are only shown when a ticket is issued.
type MemberTicket struct {
	Event        Event      `json:"event"`
	Name         string     `json:"name"`
	SessionTitle string     `json:"session_title,omitempty"`
	Area         string     `json:"area,omitempty"`
	Gate         string     `json:"gate,omitempty"`
	CheckedAt    *time.Time `json:"checked_at"`
	Revoked      bool       `json:"revoked"`
}

type FamilyRegistration struct {
	Email     string         `json:"email"`
	Phone     string         `json:"phone"`
	Members   []string       `json:"members"`
	SessionID *uuid.UUID     `json:"session_id,omitempty"`
	Area      string         `json:"area,omitempty"`
	Answers   map[string]any `json:"answers,omitempty"`
}

type TicketAssignment struct {
	SessionID    *uuid.UUID `json:"session_id,omitempty"`
	SessionTitle string     `json:"session_title,omitempty"`
	Area         string     `json:"area,omitempty"`
	Gate         string     `json:"gate,omitempty"`
}

type FamilyTicketBatch struct {
	GroupID   uuid.UUID `json:"group_id"`
	Email     string    `json:"email"`
	Event     Event     `json:"event"`
	Tickets   []Ticket  `json:"tickets"`
	EmailSent bool      `json:"email_sent"`
}
