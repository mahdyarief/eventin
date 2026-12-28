package models

import (
	"time"

	"github.com/google/uuid"
)

// Webhook is an outgoing webhook endpoint. Its HMAC secret is stored
// encrypted and only returned once, when the webhook is created.
type Webhook struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	URL        string     `json:"url"`
	Events     []string   `json:"events"`
	Active     bool       `json:"active"`
	LastStatus *int       `json:"last_status"`
	LastError  *string    `json:"last_error"`
	LastSentAt *time.Time `json:"last_sent_at"`
	CreatedBy  *uuid.UUID `json:"created_by"`
	CreatedAt  time.Time  `json:"created_at"`
}
