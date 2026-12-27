package dtos

import (
	"github.com/google/uuid"

	"eventin/internal/lib/validator"
)

const (
	maxSeriesTitleLen       = 250
	maxSeriesDescriptionLen = 1000
	maxSeriesSignerLen      = 150
	maxSeriesThemeColorLen  = 20
)

// EventSeriesBody is the request payload for creating or updating an event series.
type EventSeriesBody struct {
	Slug                        string `json:"slug"`
	Title                       string `json:"title"`
	Description                 string `json:"description"`
	CertificateThresholdPercent int    `json:"certificate_threshold_percent"`
	CertificateEnabled          bool   `json:"certificate_enabled"`
	CertificateSignerName       string `json:"certificate_signer_name"`
	CertificateSignerTitle      string `json:"certificate_signer_title"`
	ThemeColor                  string `json:"theme_color"`
}

func (dto EventSeriesBody) Validate(v *validator.MapValidator) {
	v.Field("title").Required().String().MaxLen(maxSeriesTitleLen)
	v.Field("description").String().MaxLen(maxSeriesDescriptionLen)
	v.Field("certificate_signer_name").String().MaxLen(maxSeriesSignerLen)
	v.Field("certificate_signer_title").String().MaxLen(maxSeriesSignerLen)
	v.Field("theme_color").String().MaxLen(maxSeriesThemeColorLen)
}

// LinkSeriesEventsBody replaces the ordered list of events linked to a series.
type LinkSeriesEventsBody struct {
	EventIDs []uuid.UUID `json:"event_ids"`
}
