package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	MaxSeriesSyllabusLen = 10000

	SeriesCellDraft                 = "draft"
	SeriesCellCancelledEvent        = "cancelled_event"
	SeriesCellAttended              = "attended"
	SeriesCellCancelledRegistration = "cancelled_registration"
	SeriesCellMissed                = "missed"
	SeriesCellUpcoming              = "upcoming"
	SeriesCellOngoing               = "ongoing"
)

// SeriesProgress represents unified progress counters for a single person in a series.
type SeriesProgress struct {
	AttendedCount      int  `json:"attended_count"`
	TotalSessions      int  `json:"total_sessions"`
	CompletedCount     int  `json:"completed_count"`
	AttendancePercent  *int `json:"attendance_percent"`
	ThresholdPercent   int  `json:"threshold_percent"`
	RequiredSessions   int  `json:"required_sessions"`
	Remaining          int  `json:"remaining"`
	Eligible           bool `json:"eligible"`
	CertificateEnabled bool `json:"certificate_enabled"`
}

// SeriesMatrixColumn describes one meeting column (P1..Pn) keyed by event_id.
type SeriesMatrixColumn struct {
	EventID     uuid.UUID  `json:"event_id"`
	Position    int        `json:"position"`
	Label       string     `json:"label"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	StartsAt    time.Time  `json:"starts_at"`
	Timezone    string     `json:"timezone"`
	HijriDate   string     `json:"hijri_date"`
	Status      string     `json:"status"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	IsCompleted bool       `json:"is_completed"`
	Counted     bool       `json:"counted"`
}

// SeriesMatrixCell holds one attendee's status for a single event column.
type SeriesMatrixCell struct {
	EventID           uuid.UUID  `json:"event_id"`
	Status            string     `json:"status"`
	RegistrationState string     `json:"registration_state,omitempty"`
	RegistrationID    *uuid.UUID `json:"registration_id,omitempty"`
	Reason            string     `json:"reason,omitempty"`
}

// SeriesMatrixRow summarizes one person across all columns of a series.
type SeriesMatrixRow struct {
	PersonRef         uuid.UUID                   `json:"person_ref"`
	Email             string                      `json:"email"`
	Name              string                      `json:"name"`
	IdentityConflict  bool                        `json:"identity_conflict"`
	Progress          SeriesProgress              `json:"progress"`
	Eligible          bool                        `json:"eligible"`
	CertificateID     *uuid.UUID                  `json:"certificate_id,omitempty"`
	CertificateNumber string                      `json:"certificate_number,omitempty"`
	IssuedAt          *time.Time                  `json:"issued_at,omitempty"`
	Cells             map[string]SeriesMatrixCell `json:"cells"`
}

// SeriesMatrix is the paginated admin attendance matrix for a series.
type SeriesMatrix struct {
	SeriesID                    uuid.UUID            `json:"series_id"`
	Title                       string               `json:"title"`
	TotalSessions               int                  `json:"total_sessions"`
	CompletedCount              int                  `json:"completed_count"`
	RequiredSessions            int                  `json:"required_sessions"`
	CertificateThresholdPercent int                  `json:"certificate_threshold_percent"`
	CertificateEnabled          bool                 `json:"certificate_enabled"`
	Columns                     []SeriesMatrixColumn `json:"columns"`
	Rows                        []SeriesMatrixRow    `json:"rows"`
	Total                       int                  `json:"total"`
}

// SeriesMaterialsGroup groups event materials under one meeting in the series.
type SeriesMaterialsGroup struct {
	EventID   uuid.UUID       `json:"event_id"`
	Position  int             `json:"position"`
	Label     string          `json:"label"`
	Slug      string          `json:"slug"`
	Title     string          `json:"title"`
	Status    string          `json:"status"`
	Materials []EventMaterial `json:"materials"`
}

// SeriesMaterialsResponse returns the series syllabus and materials grouped by meeting.
type SeriesMaterialsResponse struct {
	SeriesID uuid.UUID              `json:"series_id"`
	Title    string                 `json:"title"`
	Syllabus string                 `json:"syllabus"`
	Groups   []SeriesMaterialsGroup `json:"groups"`
}

// SeriesRecurrencePreviewItem represents one proposed draft event in a recurrence batch.
type SeriesRecurrencePreviewItem struct {
	Position             int       `json:"position"`
	Title                string    `json:"title"`
	Slug                 string    `json:"slug"`
	StartsAt             time.Time `json:"starts_at"`
	LocalDate            string    `json:"local_date"`
	Timezone             string    `json:"timezone"`
	RegistrationOpensAt  time.Time `json:"registration_opens_at"`
	RegistrationClosesAt time.Time `json:"registration_closes_at"`
	SessionsCount        int       `json:"sessions_count"`
	Conflict             bool      `json:"conflict"`
	ConflictReason       string    `json:"conflict_reason,omitempty"`
}

// SeriesRecurrencePreview summarizes a proposed batch of recurring draft events.
type SeriesRecurrencePreview struct {
	SourceEventID uuid.UUID                     `json:"source_event_id"`
	Frequency     string                        `json:"frequency"`
	Interval      int                           `json:"interval"`
	Count         int                           `json:"count"`
	Timezone      string                        `json:"timezone"`
	PreviewHash   string                        `json:"preview_hash"`
	HasConflicts  bool                          `json:"has_conflicts"`
	Items         []SeriesRecurrencePreviewItem `json:"items"`
}

// SeriesRecurrenceResult reports the outcome of committing a recurrence batch.
type SeriesRecurrenceResult struct {
	CreatedEventIDs []uuid.UUID       `json:"created_event_ids"`
	Items           []EventSeriesItem `json:"items"`
}

// IsSeriesEventCompleted reports whether a linked event counts as completed.
func IsSeriesEventCompleted(status string, completedAt *time.Time) bool {
	return completedAt != nil || status == EventStatusArchived
}

// FormatMeetingLabel formats the display label for a meeting position (e.g. P1, P2).
func FormatMeetingLabel(position int) string {
	return fmt.Sprintf("P%d", position)
}

// ComputeSeriesProgress computes the unified progress struct using exact integer math.
func ComputeSeriesProgress(attended, total, completed, threshold int, certEnabled bool) SeriesProgress {
	required := RequiredSessionsForCertificate(total, threshold)
	remaining := required - attended
	if remaining < 0 {
		remaining = 0
	}
	var percent *int
	if total > 0 {
		p := ComputeAttendancePercent(attended, total)
		percent = &p
	}
	return SeriesProgress{
		AttendedCount:      attended,
		TotalSessions:      total,
		CompletedCount:     completed,
		AttendancePercent:  percent,
		ThresholdPercent:   threshold,
		RequiredSessions:   required,
		Remaining:          remaining,
		Eligible:           certEnabled && IsEligibleForCertificate(attended, total, threshold),
		CertificateEnabled: certEnabled,
	}
}
