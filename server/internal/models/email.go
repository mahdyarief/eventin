package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// EmailPlaceholder describes a safe template variable available to organizers.
type EmailPlaceholder struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Example     string `json:"example"`
}

// EmailTemplateView is the API representation of a default or per-event HTML email template.
type EmailTemplateView struct {
	EventID      *uuid.UUID         `json:"event_id,omitempty"`
	Subject      string             `json:"subject"`
	BodyHTML     string             `json:"body_html"`
	DefaultSubj  string             `json:"default_subject"`
	DefaultBody  string             `json:"default_body_html"`
	PreviewSubj  string             `json:"preview_subject"`
	PreviewHTML  string             `json:"preview_html"`
	IsCustom     bool               `json:"is_custom"`
	Placeholders []EmailPlaceholder `json:"placeholders"`
	UpdatedAt    *time.Time         `json:"updated_at,omitempty"`
}

// EmailTemplateRequest updates a default or per-event email template.
type EmailTemplateRequest struct {
	Subject  string `json:"subject"`
	BodyHTML string `json:"body_html"`
	Reset    bool   `json:"reset"`
}

// EmailTemplatePreviewResponse returns a server-sanitized branded email preview.
type EmailTemplatePreviewResponse struct {
	Subject string `json:"subject"`
	HTML    string `json:"html"`
	Text    string `json:"text"`
}

// EmailJob represents a single persisted background email delivery job.
type EmailJob struct {
	ID             uuid.UUID       `json:"id"`
	EventID        *uuid.UUID      `json:"event_id,omitempty"`
	EventTitle     string          `json:"event_title,omitempty"`
	RegistrationID *uuid.UUID      `json:"registration_id,omitempty"`
	Kind           string          `json:"kind"`
	Recipient      string          `json:"recipient"`
	Subject        string          `json:"subject"`
	Payload        json.RawMessage `json:"-"`
	Status         string          `json:"status"`
	Attempts       int             `json:"attempts"`
	MaxAttempts    int             `json:"max_attempts"`
	NextAttemptAt  time.Time       `json:"next_attempt_at"`
	LockedAt       *time.Time      `json:"locked_at,omitempty"`
	SentAt         *time.Time      `json:"sent_at,omitempty"`
	LastError      string          `json:"last_error"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// EmailJobListFilter scopes listing email jobs in admin views.
type EmailJobListFilter struct {
	EventID *uuid.UUID
	Status  string
	Limit   int
}

// EmailJobHistoryFilter scopes paginated, searchable email delivery history.
type EmailJobHistoryFilter struct {
	EventID *uuid.UUID
	Status  string
	Kind    string
	Search  string
	Limit   int
	Offset  int
}

// EmailJobHistoryPage is a paginated response of email delivery jobs.
type EmailJobHistoryPage struct {
	Items  []EmailJob `json:"items"`
	Total  int        `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}
