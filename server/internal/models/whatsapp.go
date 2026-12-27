package models

import (
	"time"

	"github.com/google/uuid"
)

// WhatsAppPlaceholder describes a safe template variable available to organizers.
type WhatsAppPlaceholder struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Example     string `json:"example"`
}

// WhatsAppTemplateView is the API representation of a default or per-event
// WhatsApp share message template.
type WhatsAppTemplateView struct {
	EventID      *uuid.UUID            `json:"event_id,omitempty"`
	Body         string                `json:"body"`
	DefaultBody  string                `json:"default_body"`
	IsCustom     bool                  `json:"is_custom"`
	Placeholders []WhatsAppPlaceholder `json:"placeholders"`
	UpdatedAt    *time.Time            `json:"updated_at,omitempty"`
}

// WhatsAppTemplateRequest updates a default or per-event template.
// Setting Reset to true removes the event-level override so it inherits the default.
type WhatsAppTemplateRequest struct {
	Body  string `json:"body"`
	Reset bool   `json:"reset"`
}
