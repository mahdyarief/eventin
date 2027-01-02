package dtos

import (
	"regexp"
	"time"

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/validator"
)

const (
	maxIntegrationNameLen = 100
	maxWebhookURLLen      = 2048
	maxTokens             = 50
)

// tokenPattern bounds a scope or event type name, e.g. "events.read" or "ticket.created".
var tokenPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$`)

// CheckTokens rejects a scope or event list that is empty, too long or holds a malformed name.
func CheckTokens(field string, tokens []string) error {
	if len(tokens) == 0 || len(tokens) > maxTokens {
		return apperr.New(apperr.KindBadRequest, "%s must hold 1 to %d entries", field, maxTokens)
	}
	for _, t := range tokens {
		if len(t) > maxIntegrationNameLen || !tokenPattern.MatchString(t) {
			return apperr.New(apperr.KindBadRequest, "%s has an invalid entry %q", field, t)
		}
	}
	return nil
}

// APIKeyCreateBody creates an integration key; callers must send exactly one
// of a future expires_at or never_expires: true.
type APIKeyCreateBody struct {
	Name         string     `json:"name"`
	Scopes       []string   `json:"scopes"`
	ExpiresAt    *time.Time `json:"expires_at"`
	NeverExpires bool       `json:"never_expires"`
}

func (dto APIKeyCreateBody) Validate(v *validator.MapValidator) {
	v.Field("name").Required().String().MaxLen(maxIntegrationNameLen)
	v.Field("scopes").Required()
}

// WebhookCreateBody registers an outgoing webhook; it starts active.
type WebhookCreateBody struct {
	Name   string   `json:"name"`
	URL    string   `json:"url"`
	Events []string `json:"events"`
}

func (dto WebhookCreateBody) Validate(v *validator.MapValidator) {
	v.Field("name").Required().String().MaxLen(maxIntegrationNameLen)
	v.Field("url").Required().String().MaxLen(maxWebhookURLLen)
	v.Field("events").Required()
}

// WebhookPatchBody changes a webhook; absent fields stay as they are.
type WebhookPatchBody struct {
	Name   *string   `json:"name"`
	URL    *string   `json:"url"`
	Events *[]string `json:"events"`
	Active *bool     `json:"active"`
}

func (dto WebhookPatchBody) Validate(v *validator.MapValidator) {
	v.Field("name").String().MaxLen(maxIntegrationNameLen)
	v.Field("url").String().MaxLen(maxWebhookURLLen)
}
