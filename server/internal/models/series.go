package models

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	DefaultCertificateThresholdPercent = 75
	MinCertificateThresholdPercent     = 1
	MaxCertificateThresholdPercent     = 100
)

// EventSeries groups recurring or linked events (e.g. kajian berseri)
// for cross-event attendance tracking and certificate issuance.
type EventSeries struct {
	Base
	SoftDelete
	Slug                        string            `json:"slug"`
	Title                       string            `json:"title"`
	Description                 string            `json:"description"`
	CertificateThresholdPercent int               `json:"certificate_threshold_percent"`
	CertificateEnabled          bool              `json:"certificate_enabled"`
	CertificateSignerName       string            `json:"certificate_signer_name"`
	CertificateSignerTitle      string            `json:"certificate_signer_title"`
	ThemeColor                  string            `json:"theme_color"`
	EventsCount                 int               `json:"events_count"`
	CertificatesCount           int               `json:"certificates_count"`
	Events                      []EventSeriesItem `json:"events,omitempty"`
}

// EventSeriesItem represents an event linked to a series in display order.
type EventSeriesItem struct {
	SeriesID uuid.UUID `json:"series_id"`
	EventID  uuid.UUID `json:"event_id"`
	Position int       `json:"position"`
	Slug     string    `json:"slug"`
	Title    string    `json:"title"`
	StartsAt time.Time `json:"starts_at"`
	Timezone string    `json:"timezone"`
	Status   string    `json:"status"`
}

// SeriesCertificate represents an issued attendance certificate for a series.
type SeriesCertificate struct {
	ID                uuid.UUID `json:"id"`
	SeriesID          uuid.UUID `json:"series_id"`
	Email             string    `json:"email"`
	AttendeeName      string    `json:"attendee_name"`
	AttendedCount     int       `json:"attended_count"`
	TotalSessions     int       `json:"total_sessions"`
	AttendancePercent int       `json:"attendance_percent"`
	CertificateNumber string    `json:"certificate_number"`
	IssuedAt          time.Time `json:"issued_at"`
}

// SeriesAttendanceRow summarizes one attendee's attendance across a series.
type SeriesAttendanceRow struct {
	Email             string     `json:"email"`
	Name              string     `json:"name"`
	AttendedCount     int        `json:"attended_count"`
	TotalSessions     int        `json:"total_sessions"`
	AttendancePercent int        `json:"attendance_percent"`
	Eligible          bool       `json:"eligible"`
	CertificateID     *uuid.UUID `json:"certificate_id,omitempty"`
	CertificateNumber string     `json:"certificate_number,omitempty"`
	IssuedAt          *time.Time `json:"issued_at,omitempty"`
	AttendedEventIDs  []string   `json:"attended_event_ids"`
}

// SeriesAttendanceSummary holds series-level attendance calculation results.
type SeriesAttendanceSummary struct {
	SeriesID                    uuid.UUID             `json:"series_id"`
	Title                       string                `json:"title"`
	TotalSessions               int                   `json:"total_sessions"`
	CertificateThresholdPercent int                   `json:"certificate_threshold_percent"`
	CertificateEnabled          bool                  `json:"certificate_enabled"`
	EligibleCount               int                   `json:"eligible_count"`
	IssuedCount                 int                   `json:"issued_count"`
	Rows                        []SeriesAttendanceRow `json:"rows"`
}

// NormalizeEmail canonicalizes email addresses for cross-event matching.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NormalizeAttendeeName canonicalizes attendee names for cross-event matching
// within shared-email family registrations.
func NormalizeAttendeeName(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

// ComputeAttendancePercent calculates rounded attendance percentage (0..100).
func ComputeAttendancePercent(attended, total int) int {
	if total <= 0 || attended <= 0 {
		return 0
	}
	if attended >= total {
		return 100
	}
	return int(math.Round(float64(attended) * 100 / float64(total)))
}

// IsEligibleForCertificate checks threshold eligibility using exact integer math
// to avoid floating-point rounding drift (e.g. 3/4 at 75% => 300 >= 300).
func IsEligibleForCertificate(attended, total, thresholdPercent int) bool {
	if total <= 0 || attended <= 0 || thresholdPercent <= 0 {
		return false
	}
	return attended*100 >= thresholdPercent*total
}

// FormatCertificateNumber builds a human-readable, deterministic certificate code.
func FormatCertificateNumber(seriesSlug string, issuedAt time.Time, certID uuid.UUID) string {
	prefix := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(seriesSlug), "-", ""))
	if len(prefix) > 8 {
		prefix = prefix[:8]
	}
	if prefix == "" {
		prefix = "SERI"
	}
	year := issuedAt.UTC().Format("2006")
	shortID := strings.ToUpper(strings.ReplaceAll(certID.String(), "-", ""))
	if len(shortID) > 8 {
		shortID = shortID[len(shortID)-8:]
	}
	return fmt.Sprintf("SRT-%s-%s-%s", prefix, year, shortID)
}
