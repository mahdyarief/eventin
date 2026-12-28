package dtos

import (
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/validator"
	"eventin/internal/models"
)

const (
	maxSeriesTitleLen       = 250
	maxSeriesDescriptionLen = 1000
	maxSeriesSignerLen      = 150
	maxSeriesThemeColorLen  = 20
)

// EventSeriesBody is the request payload for creating or updating an event series.
type EventSeriesBody struct {
	Slug                        string  `json:"slug"`
	Title                       string  `json:"title"`
	Description                 string  `json:"description"`
	Syllabus                    *string `json:"syllabus"`
	IsPublic                    *bool   `json:"is_public"`
	CertificateThresholdPercent int     `json:"certificate_threshold_percent"`
	CertificateEnabled          bool    `json:"certificate_enabled"`
	CertificateSignerName       string  `json:"certificate_signer_name"`
	CertificateSignerTitle      string  `json:"certificate_signer_title"`
	ThemeColor                  string  `json:"theme_color"`
}

func (dto EventSeriesBody) Validate(v *validator.MapValidator) {
	v.Field("title").Required().String().MaxLen(maxSeriesTitleLen)
	v.Field("description").String().MaxLen(maxSeriesDescriptionLen)
	if dto.Syllabus != nil {
		v.Field("syllabus").String().MaxLen(models.MaxSeriesSyllabusLen)
	}
	v.Field("certificate_signer_name").String().MaxLen(maxSeriesSignerLen)
	v.Field("certificate_signer_title").String().MaxLen(maxSeriesSignerLen)
	v.Field("theme_color").String().MaxLen(maxSeriesThemeColorLen)
}

// LinkSeriesEventsBody replaces the ordered list of events linked to a series.
type LinkSeriesEventsBody struct {
	EventIDs          []uuid.UUID `json:"event_ids"`
	ExpectedUpdatedAt *time.Time  `json:"expected_updated_at"`
}

// UpdateSeriesEventCompletionBody marks or unmarks a linked event as completed.
type UpdateSeriesEventCompletionBody struct {
	Completed         bool       `json:"completed"`
	ExpectedUpdatedAt *time.Time `json:"expected_updated_at"`
}

// SeriesMatrixQuery filters and paginates the admin attendance matrix.
type SeriesMatrixQuery struct {
	Search  string `query:"search"`
	EventID string `query:"event_id"`
	Status  string `query:"status"`
	Limit   int    `query:"limit"`
	Offset  int    `query:"offset"`
}

func (q SeriesMatrixQuery) Validate(v *validator.MapValidator) {
	v.Field("search").String().MaxLen(200)
	v.Field("event_id").String().MaxLen(64)
	v.Field("status").String().MaxLen(40)
}

// Clamp normalizes pagination defaults and bounds for the matrix endpoint.
func (q *SeriesMatrixQuery) Clamp() {
	if q.Limit <= 0 {
		q.Limit = 25
	}
	if q.Limit > 100 {
		q.Limit = 100
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
}

// SeriesRecurrenceBody is the request payload for previewing or committing recurring series drafts.
type SeriesRecurrenceBody struct {
	SourceEventID uuid.UUID `json:"source_event_id"`
	Frequency     string    `json:"frequency"`
	Interval      int       `json:"interval"`
	Count         int       `json:"count"`
	Until         string    `json:"until"`
	Title         string    `json:"title"`
	PreviewHash   string    `json:"preview_hash"`
}
