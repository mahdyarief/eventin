package models

import (
	"time"

	"github.com/google/uuid"
)

// PublicCheckinLink lets anyone holding its token check tickets in at one
// gate of one event until it expires or is revoked.
type PublicCheckinLink struct {
	ID        uuid.UUID  `json:"id"`
	EventID   uuid.UUID  `json:"event_id"`
	Label     string     `json:"label"`
	Gate      string     `json:"gate"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	CreatedBy uuid.UUID  `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	// Token is the raw secret, returned only by the create call.
	Token string `json:"token,omitempty"`
}

// ActiveCheckinLink is what a public scan needs from a valid link.
type ActiveCheckinLink struct {
	EventID   uuid.UUID
	Gate      string
	CreatedBy uuid.UUID
}

// TicketTOTP is the rolling QR an attendee shows instead of the static one.
type TicketTOTP struct {
	Payload   string `json:"payload"`
	Code      string `json:"code"`
	ExpiresIn int    `json:"expires_in"`
}
