package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	RSVPStatusPending      = "pending"
	RSVPStatusAttending    = "attending"
	RSVPStatusNotAttending = "not_attending"
)

type Ticket struct {
	QR              string     `json:"qr"`
	Name            string     `json:"name"`
	Code            string     `json:"code"`
	Token           string     `json:"token"`
	SessionID       *uuid.UUID `json:"session_id,omitempty"`
	SessionTitle    string     `json:"session_title,omitempty"`
	Area            string     `json:"area,omitempty"`
	Gate            string     `json:"gate,omitempty"`
	RSVPStatus      string     `json:"rsvp_status,omitempty"`
	RSVPUpdatedAt   *time.Time `json:"rsvp_updated_at,omitempty"`
	ApprovalStatus  string     `json:"approval_status,omitempty"`
	PendingApproval bool       `json:"pending_approval,omitempty"`
	CancelledAt     *time.Time `json:"cancelled_at,omitempty"`
	CheckedAt       *time.Time `json:"checked_at,omitempty"`
	Event           Event      `json:"event"`
	EmailSent       bool       `json:"email_sent"`
}

// MemberTicket omits the secrets that are only shown when a ticket is issued.
type MemberTicket struct {
	Event          Event      `json:"event"`
	RegistrationID *uuid.UUID `json:"registration_id,omitempty"`
	Name           string     `json:"name"`
	SessionTitle   string     `json:"session_title,omitempty"`
	Area           string     `json:"area,omitempty"`
	Gate           string     `json:"gate,omitempty"`
	RSVPStatus     string     `json:"rsvp_status,omitempty"`
	CheckedAt      *time.Time `json:"checked_at"`
	CancelledAt    *time.Time `json:"cancelled_at,omitempty"`
	Revoked        bool       `json:"revoked"`
}

type TicketRSVPState struct {
	Name          string     `json:"name"`
	RSVPStatus    string     `json:"rsvp_status"`
	RSVPUpdatedAt *time.Time `json:"rsvp_updated_at,omitempty"`
	CancelledAt   *time.Time `json:"cancelled_at,omitempty"`
	SessionTitle  string     `json:"session_title,omitempty"`
	Area          string     `json:"area,omitempty"`
	Gate          string     `json:"gate,omitempty"`
}

type FamilyMemberInput struct {
	Name string `json:"name"`
	Area string `json:"area,omitempty"`
}

type FamilyRegistration struct {
	Email       string              `json:"email"`
	Phone       string              `json:"phone"`
	Members     []string            `json:"members"`
	MemberItems []FamilyMemberInput `json:"member_items,omitempty"`
	SessionID   *uuid.UUID          `json:"session_id,omitempty"`
	Area        string              `json:"area,omitempty"`
	InviteCode  string              `json:"invite_code,omitempty"`
	InviteToken string              `json:"invite_token,omitempty"`
	Answers     map[string]any      `json:"answers,omitempty"`
}

type TicketAssignment struct {
	SessionID    *uuid.UUID `json:"session_id,omitempty"`
	SessionTitle string     `json:"session_title,omitempty"`
	Area         string     `json:"area,omitempty"`
	Gate         string     `json:"gate,omitempty"`
}

type FamilyTicketBatch struct {
	GroupID         uuid.UUID `json:"group_id"`
	Email           string    `json:"email"`
	Event           Event     `json:"event"`
	Tickets         []Ticket  `json:"tickets"`
	PendingApproval bool      `json:"pending_approval,omitempty"`
	EmailSent       bool      `json:"email_sent"`
}
