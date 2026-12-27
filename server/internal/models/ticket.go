package models

import "time"

type Ticket struct {
	QR        string `json:"qr"`
	Name      string `json:"name"`
	Code      string `json:"code"`
	Token     string `json:"token"`
	Event     Event  `json:"event"`
	EmailSent bool   `json:"email_sent"`
}

// MemberTicket omits the secrets that are only shown when a ticket is issued.
type MemberTicket struct {
	Event     Event      `json:"event"`
	Name      string     `json:"name"`
	CheckedAt *time.Time `json:"checked_at"`
	Revoked   bool       `json:"revoked"`
}
