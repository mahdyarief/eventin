package models

import (
	"time"

	"github.com/google/uuid"
)

// Material access policy values stored in event_materials.access_policy.
const (
	MaterialAccessPublic   = "public"
	MaterialAccessAttended = "attended"
	MaterialAccessCatchUp  = "catch_up"
)

// Public meeting lifecycle phase values, kept distinct from registration state.
const (
	SeriesPhaseUpcoming  = "upcoming"
	SeriesPhaseOngoing   = "ongoing"
	SeriesPhaseCompleted = "completed"
	SeriesPhaseCancelled = "cancelled"
)

// Series attendance cell statuses ordered by priority (top wins).
const (
	CellStatusDraft                 = "draft"
	CellStatusCancelledEvent        = "cancelled_event"
	CellStatusAttended              = "attended"
	CellStatusCancelledRegistration = "cancelled_registration"
	CellStatusMissed                = "missed"
	CellStatusUpcoming              = "upcoming"
	CellStatusOngoing               = "ongoing"
)

// Registration state values surfaced separately from attendance status.
const (
	RegistrationStateNone      = "none"
	RegistrationStatePending   = "pending"
	RegistrationStateApproved  = "approved"
	RegistrationStateRejected  = "rejected"
	RegistrationStateCancelled = "cancelled"
	RegistrationStateRevoked   = "revoked"
	RegistrationStateOpen      = "open"
	RegistrationStateNotOpen   = "not_open"
	RegistrationStateClosed    = "closed"
	RegistrationStateFull      = "full"
)

// Stable reason codes consumed by the web portal UI.
const (
	ReasonPublicOpen                 = "public_open"
	ReasonAttended                   = "attended"
	ReasonCatchUpAllowed             = "catch_up_allowed"
	ReasonRequiresLogin              = "requires_login"
	ReasonRequiresAttendance         = "requires_attendance"
	ReasonRequiresActiveRegistration = "requires_active_registration"
	ReasonPrivateEvent               = "private_event"
	ReasonCancelledEvent             = "cancelled_event"
	ReasonDraftEvent                 = "draft_event"
	ReasonNotCompleted               = "not_completed"
	ReasonNotRegistered              = "not_registered"
	ReasonNoCheckIn                  = "no_checkin"
	ReasonRegistrationCancelled      = "registration_cancelled"
	ReasonRegistrationPending        = "registration_pending"
	ReasonRegistrationRejected       = "registration_rejected"
	ReasonTicketRevoked              = "ticket_revoked"
	ReasonRegistrationOpen           = "registration_open"
	ReasonRegistrationNotOpen        = "registration_not_open"
	ReasonRegistrationClosed         = "registration_closed"
	ReasonEventFull                  = "event_full"
	ReasonIdentityConflict           = "identity_conflict"
)

// SeriesProgress holds the server-computed progress snapshot for one person in a series.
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

// SeriesMaterialItem is the safe metadata projection for public and member listings.
// It intentionally omits external URLs, file names, paths, and tokens.
type SeriesMaterialItem struct {
	ID             uuid.UUID  `json:"id"`
	Title          string     `json:"title"`
	MaterialType   string     `json:"material_type"`
	AccessPolicy   string     `json:"access_policy"`
	CanOpen        bool       `json:"can_open"`
	Reason         string     `json:"reason"`
	LastAccessedAt *time.Time `json:"last_accessed_at,omitempty"`
}

// PublicSeriesDetail is the public-facing projection of a published series.
type PublicSeriesDetail struct {
	ID                 uuid.UUID             `json:"id"`
	Title              string                `json:"title"`
	Slug               string                `json:"slug"`
	Description        string                `json:"description"`
	Syllabus           string                `json:"syllabus"`
	CertificateEnabled bool                  `json:"certificate_enabled"`
	ThresholdPercent   int                   `json:"threshold_percent"`
	Meetings           []PublicSeriesMeeting `json:"meetings"`
}

// PublicSeriesMeeting describes one visible meeting on /s/:slug.
type PublicSeriesMeeting struct {
	Position          int                  `json:"position"`
	EventID           uuid.UUID            `json:"event_id"`
	Slug              string               `json:"slug"`
	Title             string               `json:"title"`
	Speaker           string               `json:"speaker"`
	Location          string               `json:"location"`
	StartsAt          time.Time            `json:"starts_at"`
	Timezone          string               `json:"timezone"`
	Phase             string               `json:"phase"`
	RegistrationState string               `json:"registration_state"`
	Reason            string               `json:"reason"`
	Materials         []SeriesMaterialItem `json:"materials"`
}

// SeriesCertificateSummary carries the issued certificate snapshot for member views.
type SeriesCertificateSummary struct {
	ID                uuid.UUID `json:"id"`
	CertificateNumber string    `json:"certificate_number"`
	IssuedAt          time.Time `json:"issued_at"`
	AttendedCount     int       `json:"attended_count"`
	TotalSessions     int       `json:"total_sessions"`
	AttendancePercent int       `json:"attendance_percent"`
}

// MemberNextMeeting points to the next relevant meeting for a member card.
type MemberNextMeeting struct {
	EventID  uuid.UUID `json:"event_id"`
	Position int       `json:"position"`
	Slug     string    `json:"slug"`
	Title    string    `json:"title"`
	StartsAt time.Time `json:"starts_at"`
	Timezone string    `json:"timezone"`
	Phase    string    `json:"phase"`
}

// MemberSeriesCard is one series entry returned by GET /api/v1/me/series.
type MemberSeriesCard struct {
	ID     uuid.UUID                `json:"id"`
	Title  string                   `json:"title"`
	Slug   *string                  `json:"slug"`
	People []MemberSeriesPersonCard `json:"people"`
}

// MemberSeriesPersonCard summarizes one normalized attendee identity inside a series.
type MemberSeriesPersonCard struct {
	PersonRef         uuid.UUID                 `json:"person_ref"`
	Name              string                    `json:"name"`
	Progress          SeriesProgress            `json:"progress"`
	MissedCount       int                       `json:"missed_count"`
	UnreadMissedCount int                       `json:"unread_missed_count"`
	IdentityConflict  bool                      `json:"identity_conflict"`
	NextMeeting       *MemberNextMeeting        `json:"next_meeting,omitempty"`
	Certificate       *SeriesCertificateSummary `json:"certificate,omitempty"`
}

// MemberSeriesDetail is returned by GET /api/v1/me/series/:id/people/:person_ref.
type MemberSeriesDetail struct {
	SeriesID         uuid.UUID                 `json:"series_id"`
	Title            string                    `json:"title"`
	Slug             *string                   `json:"slug"`
	Syllabus         string                    `json:"syllabus"`
	PersonRef        uuid.UUID                 `json:"person_ref"`
	Name             string                    `json:"name"`
	IdentityConflict bool                      `json:"identity_conflict"`
	Progress         SeriesProgress            `json:"progress"`
	Meetings         []MemberSeriesMeeting     `json:"meetings"`
	Certificate      *SeriesCertificateSummary `json:"certificate,omitempty"`
}

// MemberSeriesMeeting is one meeting row in a member's series detail view.
type MemberSeriesMeeting struct {
	EventID           uuid.UUID            `json:"event_id"`
	Position          int                  `json:"position"`
	Slug              string               `json:"slug"`
	Title             string               `json:"title"`
	Speaker           string               `json:"speaker"`
	Location          string               `json:"location"`
	StartsAt          time.Time            `json:"starts_at"`
	Timezone          string               `json:"timezone"`
	Status            string               `json:"status"`
	RegistrationState string               `json:"registration_state"`
	Reason            string               `json:"reason"`
	IsPrivate         bool                 `json:"is_private"`
	Redacted          bool                 `json:"redacted"`
	Materials         []SeriesMaterialItem `json:"materials"`
}

// MaterialOpenResult contains the resolved delivery target after authorization passes.
type MaterialOpenResult struct {
	MaterialID   uuid.UUID `json:"material_id"`
	Title        string    `json:"title"`
	MaterialType string    `json:"material_type"`
	ExternalURL  string    `json:"external_url,omitempty"`
	FileName     string    `json:"-"`
	OriginalName string    `json:"original_name,omitempty"`
}

// MaterialAccessRecord captures an access audit row for material_accesses.
type MaterialAccessRecord struct {
	MaterialID      uuid.UUID `json:"material_id"`
	RegistrationID  uuid.UUID `json:"registration_id"`
	FirstAccessedAt time.Time `json:"first_accessed_at"`
	LastAccessedAt  time.Time `json:"last_accessed_at"`
}
