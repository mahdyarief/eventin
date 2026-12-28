package models

import (
	"time"

	"github.com/google/uuid"
)

// Offline manifest ticket states, as the scanner shows them without a network.
const (
	OfflineTicketActive    = "active"
	OfflineTicketCheckedIn = "checked_in"
	OfflineTicketRevoked   = "revoked"
	OfflineTicketCancelled = "cancelled"
)

// OfflineManifestTicket is one ticket a scanner may validate offline. It holds
// only SHA-256 digests of the credentials and the holder's initials: never a
// raw token, code or full name.
type OfflineManifestTicket struct {
	CodeHash  string     `json:"code_hash"`
	TokenHash string     `json:"token_hash"`
	Status    string     `json:"status"`
	SessionID *uuid.UUID `json:"session_id"`
	Gate      string     `json:"gate"`
	Initials  string     `json:"initials"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// OfflineManifest is the per-event snapshot a scanner downloads before going offline.
type OfflineManifest struct {
	EventID     uuid.UUID               `json:"event_id"`
	GeneratedAt time.Time               `json:"generated_at"`
	Tickets     []OfflineManifestTicket `json:"tickets"`
}
