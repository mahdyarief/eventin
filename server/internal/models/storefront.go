package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	StorefrontStateLive    = "live"
	StorefrontStateDraft   = "draft"
	StorefrontStateHistory = "history"
)

// StorefrontState mirrors the singleton storefront_state row.
// Nil numbers represent the built-in default (revision 0) or no draft.
type StorefrontState struct {
	LiveNumber  *int
	DraftNumber *int
}

// LiveRevision returns the active live revision number, or 0 for defaults.
func (s StorefrontState) LiveRevision() int {
	if s.LiveNumber == nil {
		return 0
	}
	return *s.LiveNumber
}

// HeadRevision returns the revision callers must send as expected_revision.
func (s StorefrontState) HeadRevision() int {
	if s.DraftNumber != nil {
		return *s.DraftNumber
	}
	return s.LiveRevision()
}

// StorefrontRevisionState classifies a revision number relative to state.
func StorefrontRevisionState(number int, state StorefrontState) string {
	if state.LiveNumber != nil && *state.LiveNumber == number {
		return StorefrontStateLive
	}
	if state.DraftNumber != nil && *state.DraftNumber == number {
		return StorefrontStateDraft
	}
	return StorefrontStateHistory
}

// StorefrontSEO mirrors storefront.SEO for JSON responses without coupling models to lib packages.
type StorefrontSEO struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

// StorefrontConfig mirrors storefront.Config for JSON responses.
type StorefrontConfig struct {
	SchemaVersion int               `json:"schema_version"`
	Theme         map[string]string `json:"theme"`
	SEO           StorefrontSEO     `json:"seo"`
}

// StorefrontContrast mirrors storefront.Contrast for JSON responses.
type StorefrontContrast struct {
	Foreground string  `json:"foreground"`
	Background string  `json:"background"`
	Ratio      float64 `json:"ratio"`
	Required   float64 `json:"required"`
}

// StorefrontRevisionRow holds one row read from storefront_revisions.
type StorefrontRevisionRow struct {
	Number        int
	ID            uuid.UUID
	SchemaVersion int
	Config        json.RawMessage
	Note          string
	RestoredFrom  *int
	CreatedBy     *uuid.UUID
	CreatedByName *string
	APIKeyID      *uuid.UUID
	APIKeyName    *string
	CreatedAt     time.Time
	PublishedAt   *time.Time
}

// StorefrontView is the REST payload for viewing a storefront revision.
type StorefrontView struct {
	Revision         int                  `json:"revision"`
	Config           StorefrontConfig     `json:"config"`
	ResolvedTheme    map[string]string    `json:"resolved_theme"`
	Contrast         []StorefrontContrast `json:"contrast"`
	LiveRevision     int                  `json:"live_revision"`
	PreviousRevision *int                 `json:"previous_revision,omitempty"`
	DraftRevision    *int                 `json:"draft_revision"`
	HeadRevision     int                  `json:"head_revision"`
}

// NewStorefrontView assembles the REST payload from resolved theme values and state pointers.
func NewStorefrontView(revision int, cfg StorefrontConfig, resolvedTheme map[string]string, contrast []StorefrontContrast, state StorefrontState) StorefrontView {
	if cfg.Theme == nil {
		cfg.Theme = map[string]string{}
	}
	if contrast == nil {
		contrast = []StorefrontContrast{}
	}
	return StorefrontView{
		Revision:      revision,
		Config:        cfg,
		ResolvedTheme: resolvedTheme,
		Contrast:      contrast,
		LiveRevision:  state.LiveRevision(),
		DraftRevision: state.DraftNumber,
		HeadRevision:  state.HeadRevision(),
	}
}

// StorefrontSwatches summarizes the primary visual colors of a revision.
type StorefrontSwatches struct {
	Background string `json:"background"`
	Primary    string `json:"primary"`
	Accent     string `json:"accent"`
}

// NewStorefrontSwatches picks the preview swatches from the resolved palette.
func NewStorefrontSwatches(resolved map[string]string) StorefrontSwatches {
	return StorefrontSwatches{
		Background: resolved["background"],
		Primary:    resolved["primary"],
		Accent:     resolved["accent"],
	}
}

// StorefrontRevision is one history item returned by GET /storefront/revisions.
type StorefrontRevision struct {
	Number        int                `json:"number"`
	SchemaVersion int                `json:"schema_version"`
	Note          string             `json:"note"`
	State         string             `json:"state"`
	RestoredFrom  *int               `json:"restored_from"`
	CreatedByName *string            `json:"created_by_name"`
	APIKeyName    *string            `json:"api_key_name"`
	CreatedAt     time.Time          `json:"created_at"`
	PublishedAt   *time.Time         `json:"published_at"`
	Swatches      StorefrontSwatches `json:"swatches"`
}
