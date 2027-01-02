package dtos

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"

	"eventin/internal/lib/apperr"
)

const (
	StorefrontMaxNoteRunes         = 200
	StorefrontDefaultHistoryLimit  = 20
	StorefrontMaxHistoryLimit      = 50
	StorefrontRevisionKindLive     = "live"
	StorefrontRevisionKindDraft    = "draft"
	StorefrontRevisionKindNumbered = "number"
)

// StorefrontPatchDraftBody is the payload for PATCH /api/v1/storefront/draft.
// Theme and SEO stay raw so duplicate keys and non-string values become 422 issues.
type StorefrontPatchDraftBody struct {
	ExpectedRevision *int            `json:"expected_revision"`
	Theme            json.RawMessage `json:"theme"`
	SEO              json.RawMessage `json:"seo"`
	Note             string          `json:"note"`
}

// StorefrontDiscardDraftBody is the payload for DELETE /api/v1/storefront/draft.
type StorefrontDiscardDraftBody struct {
	ExpectedRevision *int `json:"expected_revision"`
}

// StorefrontPublishBody is the payload for POST /api/v1/storefront/publish.
type StorefrontPublishBody struct {
	Revision *int `json:"revision"`
}

// StorefrontRollbackBody is the payload for POST /api/v1/storefront/rollback.
type StorefrontRollbackBody struct {
	Revision             *int `json:"revision"`
	ExpectedLiveRevision *int `json:"expected_live_revision"`
}

// StorefrontImportBody is the payload for POST /api/v1/storefront/import.
type StorefrontImportBody struct {
	ExpectedRevision *int            `json:"expected_revision"`
	Document         json.RawMessage `json:"document"`
}

// ParseStorefrontRevisionQuery parses ?revision=live|draft|<n>. Empty defaults to live.
func ParseStorefrontRevisionQuery(raw string) (kind string, number int, err error) {
	trimmed := strings.TrimSpace(raw)
	switch trimmed {
	case "", StorefrontRevisionKindLive:
		return StorefrontRevisionKindLive, 0, nil
	case StorefrontRevisionKindDraft:
		return StorefrontRevisionKindDraft, 0, nil
	}
	if !isASCIIUnsignedInt(trimmed) {
		return "", 0, apperr.New(apperr.KindBadRequest, "Parameter revision harus live, draft, atau angka >= 0.")
	}
	n, err := strconv.Atoi(trimmed)
	if err != nil || n < 0 || n > math.MaxInt32 {
		return "", 0, apperr.New(apperr.KindBadRequest, "Parameter revision harus live, draft, atau angka antara 0 dan %d.", math.MaxInt32)
	}
	return StorefrontRevisionKindNumbered, n, nil
}

// ParseStorefrontHistoryQuery validates limit (1-50, default 20) and optional before cursor (1..MaxInt32).
func ParseStorefrontHistoryQuery(limitRaw, beforeRaw string) (limit int, before *int, err error) {
	limit = StorefrontDefaultHistoryLimit
	if trimmed := strings.TrimSpace(limitRaw); trimmed != "" {
		if !isASCIIUnsignedInt(trimmed) {
			return 0, nil, apperr.New(apperr.KindBadRequest, "Parameter limit harus angka antara 1 dan 50.")
		}
		n, parseErr := strconv.Atoi(trimmed)
		if parseErr != nil || n < 1 || n > StorefrontMaxHistoryLimit {
			return 0, nil, apperr.New(apperr.KindBadRequest, "Parameter limit harus angka antara 1 dan 50.")
		}
		limit = n
	}

	trimmedBefore := strings.TrimSpace(beforeRaw)
	if trimmedBefore == "" {
		return limit, nil, nil
	}
	if !isASCIIUnsignedInt(trimmedBefore) {
		return 0, nil, apperr.New(apperr.KindBadRequest, "Parameter before harus angka antara 1 dan %d.", math.MaxInt32)
	}
	n, parseErr := strconv.Atoi(trimmedBefore)
	if parseErr != nil || n < 1 || n > math.MaxInt32 {
		return 0, nil, apperr.New(apperr.KindBadRequest, "Parameter before harus angka antara 1 dan %d.", math.MaxInt32)
	}
	return limit, &n, nil
}

func isASCIIUnsignedInt(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
