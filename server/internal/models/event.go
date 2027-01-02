package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	EventStatusDraft     = "draft"
	EventStatusPublished = "published"
	EventStatusClosed    = "closed"
	EventStatusCancelled = "cancelled"
	EventStatusArchived  = "archived"

	MinTicketsPerContact = 1
	MaxTicketsPerContact = 20

	AreaIkhwan = "ikhwan"
	AreaAkhwat = "akhwat"
)

// SeatAvailability is the single server-derived breakdown of event seat counts.
// WaitlistOffered must include only active, non-expired offers (offer_expires_at > now).
type SeatAvailability struct {
	Capacity        int `json:"capacity"`
	Registered      int `json:"registered"`
	WaitlistOffered int `json:"waitlist_offered"`
	Bookable        int `json:"bookable"`
}

// ComputeSeatAvailability returns the unified seat breakdown across public,
// registration, and monitor views.
func ComputeSeatAvailability(capacity, registered, waitlistOffered int) SeatAvailability {
	if registered < 0 {
		registered = 0
	}
	if waitlistOffered < 0 {
		waitlistOffered = 0
	}
	bookable := 0
	if capacity > registered+waitlistOffered {
		bookable = capacity - registered - waitlistOffered
	}
	return SeatAvailability{
		Capacity:        capacity,
		Registered:      registered,
		WaitlistOffered: waitlistOffered,
		Bookable:        bookable,
	}
}

type EventLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// PublicEventSeries is the public series an event belongs to, set only on public event payloads.
type PublicEventSeries struct {
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	Position int    `json:"position"`
}

type Event struct {
	ID                           uuid.UUID          `json:"id"`
	Slug                         string             `json:"slug"`
	Title                        string             `json:"title"`
	Subtitle                     string             `json:"subtitle"`
	OrganizerName                string             `json:"organizer_name"`
	HijriDate                    string             `json:"hijri_date"`     // verbatim from the organizer; never recomputed
	EndTimeLabel                 string             `json:"end_time_label"` // free text, e.g. "Dzuhur"
	RequirePhone                 bool               `json:"require_phone"`
	Price                        int                `json:"price"` // whole rupiah, 0 = free; information only
	Speaker                      string             `json:"speaker"`
	SpeakerID                    *uuid.UUID         `json:"speaker_id,omitempty"`
	Location                     string             `json:"location"`
	LocationID                   *uuid.UUID         `json:"location_id,omitempty"`
	LocationMapsURL              string             `json:"location_maps_url,omitempty"`
	Gate                         string             `json:"gate"`
	StartsAt                     time.Time          `json:"starts_at"`
	Timezone                     string             `json:"timezone"`
	RegistrationOpensAt          time.Time          `json:"registration_opens_at"`
	RegistrationClosesAt         time.Time          `json:"registration_closes_at"`
	Capacity                     int                `json:"capacity"`
	EnableAreaQuota              bool               `json:"enable_area_quota"`
	IkhwanCapacity               *int               `json:"ikhwan_capacity,omitempty"`
	AkhwatCapacity               *int               `json:"akhwat_capacity,omitempty"`
	IkhwanGate                   string             `json:"ikhwan_gate"`
	AkhwatGate                   string             `json:"akhwat_gate"`
	IkhwanRegistered             int                `json:"ikhwan_registered"`
	AkhwatRegistered             int                `json:"akhwat_registered"`
	AllowFamilyRegistration      bool               `json:"allow_family_registration"`
	MaxTicketsPerContact         int                `json:"max_tickets_per_contact"`
	WaitlistOfferHours           int                `json:"waitlist_offer_hours"`
	WaitlistOffered              int                `json:"waitlist_offered"`
	WaitlistWaiting              int                `json:"waitlist_waiting"`
	IsPrivate                    bool               `json:"is_private"`
	IsSeries                     bool               `json:"is_series"`
	Series                       *PublicEventSeries `json:"series,omitempty"`
	RequireApproval              bool               `json:"require_approval"`
	AllowReentry                 bool               `json:"allow_reentry"`
	ConsumptionEnabled           bool               `json:"consumption_enabled"`
	ConsumptionPortionsPerPerson int                `json:"consumption_portions_per_person"`
	ConsumptionFieldKey          string             `json:"consumption_field_key,omitempty"`
	ConsumptionNote              string             `json:"consumption_note,omitempty"`
	PendingApprovals             int                `json:"pending_approvals"`
	Status                       string             `json:"status"`
	CancelledAt                  *time.Time         `json:"cancelled_at"`
	CancelReason                 string             `json:"cancel_reason"`
	ArchivedAt                   *time.Time         `json:"archived_at"`
	BannerFile                   string             `json:"-"`
	BannerURL                    string             `json:"banner_url"`
	DescriptionHTML              string             `json:"description_html"`
	ThemeColor                   string             `json:"theme_color"`
	CTAText                      string             `json:"cta_text"`
	ExtraLinks                   []EventLink        `json:"extra_links"`
	TicketHolderInfo             string             `json:"ticket_holder_info,omitempty"`
	WhatsAppTemplate             string             `json:"whatsapp_template,omitempty"`
	Registered                   int                `json:"registered"`
	CheckedIn                    int                `json:"checked_in"`
	PageViews                    int64              `json:"page_views,omitempty"`
	ConversionRate               float64            `json:"conversion_rate,omitempty"`
	Role                         string             `json:"role,omitempty"`
	StaffRole                    string             `json:"-"`                 // caller's real event_staff role; Role may show "manager" instead
	Version                      string             `json:"version,omitempty"` // changes on every write to the row
	Sessions                     []EventSession     `json:"sessions,omitempty"`
	FormFields                   []EventFormField   `json:"form_fields,omitempty"`
}

type Registration struct {
	Name        string         `json:"name"`
	Email       string         `json:"email"`
	Phone       string         `json:"phone"`
	SessionID   *uuid.UUID     `json:"session_id,omitempty"`
	Area        string         `json:"area,omitempty"`
	InviteCode  string         `json:"invite_code,omitempty"`
	InviteToken string         `json:"invite_token,omitempty"`
	Answers     map[string]any `json:"answers,omitempty"`
}

type CheckIn struct {
	RegistrationID *uuid.UUID `json:"registration_id,omitempty"`
	Name           string     `json:"name"`
	CheckedAt      time.Time  `json:"checked_at"`
	CheckedOutAt   *time.Time `json:"checked_out_at,omitempty"`
	Result         string     `json:"result"`
	Gate           string     `json:"gate,omitempty"`
	SessionTitle   string     `json:"session_title,omitempty"`
	ReentryCount   int        `json:"reentry_count,omitempty"`
	Message        string     `json:"message,omitempty"`
}

type CheckInCandidate struct {
	ID             uuid.UUID  `json:"id"`
	Name           string     `json:"name"`
	Phone          string     `json:"phone"`
	SessionTitle   string     `json:"session_title,omitempty"`
	Area           string     `json:"area,omitempty"`
	Gate           string     `json:"gate,omitempty"`
	ApprovalStatus string     `json:"approval_status"`
	CancelledAt    *time.Time `json:"cancelled_at,omitempty"`
	Revoked        bool       `json:"revoked"`
	CheckedAt      *time.Time `json:"checked_at,omitempty"`
	CheckedOutAt   *time.Time `json:"checked_out_at,omitempty"`
	CheckedInGate  string     `json:"checked_in_gate,omitempty"`
	ReentryCount   int        `json:"reentry_count,omitempty"`
	Status         string     `json:"status"`
}

type Attendee struct {
	ID uuid.UUID `json:"id"`
	Registration
	RegistrationGroupID *uuid.UUID `json:"registration_group_id,omitempty"`
	SessionTitle        string     `json:"session_title,omitempty"`
	AssignedGate        string     `json:"assigned_gate,omitempty"`
	RSVPStatus          string     `json:"rsvp_status"`
	RSVPUpdatedAt       *time.Time `json:"rsvp_updated_at,omitempty"`
	ApprovalStatus      string     `json:"approval_status"`
	ApprovalNote        string     `json:"approval_note,omitempty"`
	ApprovedAt          *time.Time `json:"approved_at,omitempty"`
	RejectedAt          *time.Time `json:"rejected_at,omitempty"`
	InviteID            *uuid.UUID `json:"invite_id,omitempty"`
	CancelledAt         *time.Time `json:"cancelled_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	CheckedAt           *time.Time `json:"checked_at"`
	CheckedOutAt        *time.Time `json:"checked_out_at,omitempty"`
	CheckInStatus       string     `json:"checkin_status,omitempty"`
	ReentryCount        int        `json:"reentry_count,omitempty"`
	Gate                string     `json:"gate"`
	RevokedAt           *time.Time `json:"revoked_at"`
	Revoked             bool       `json:"revoked"`
	Status              string     `json:"status"`
}

type AttendeeTicket struct {
	Attendee Attendee `json:"attendee"`
	Ticket   Ticket   `json:"ticket"`
}

type AttendeeImportRow struct {
	Row    int    `json:"row"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}

type AttendeeImportSummary struct {
	Filename       string              `json:"filename"`
	TotalRows      int                 `json:"total_rows"`
	ValidCount     int                 `json:"valid_count"`
	ImportedCount  int                 `json:"imported_count"`
	DuplicateCount int                 `json:"duplicate_count"`
	InvalidCount   int                 `json:"invalid_count"`
	OverQuotaCount int                 `json:"over_quota_count"`
	Capacity       int                 `json:"capacity"`
	Registered     int                 `json:"registered"`
	Remaining      int                 `json:"remaining"`
	Rows           []AttendeeImportRow `json:"rows"`
}

type AttendeeBulkItem struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name,omitempty"`
	Email     string    `json:"email,omitempty"`
	Status    string    `json:"status"`
	Reason    string    `json:"reason,omitempty"`
	EmailSent bool      `json:"email_sent,omitempty"`
}

type AttendeeBulkResult struct {
	Action       string             `json:"action"`
	Total        int                `json:"total"`
	SuccessCount int                `json:"success_count"`
	FailedCount  int                `json:"failed_count"`
	Items        []AttendeeBulkItem `json:"items"`
}

type DirectoryAttendee struct {
	Email              string    `json:"email"`
	Name               string    `json:"name"`
	Phone              string    `json:"phone"`
	TotalRegistrations int       `json:"total_registrations"`
	CheckedInCount     int       `json:"checked_in_count"`
	RevokedCount       int       `json:"revoked_count"`
	LastRegisteredAt   time.Time `json:"last_registered_at"`
}

type DirectoryAttendeeList struct {
	Items  []DirectoryAttendee `json:"items"`
	Total  int                 `json:"total"`
	Limit  int                 `json:"limit"`
	Offset int                 `json:"offset"`
}

type DirectoryRegistration struct {
	ID         uuid.UUID  `json:"id"`
	EventID    uuid.UUID  `json:"event_id"`
	EventSlug  string     `json:"event_slug"`
	EventTitle string     `json:"event_title"`
	StartsAt   time.Time  `json:"starts_at"`
	Timezone   string     `json:"timezone"`
	HijriDate  string     `json:"hijri_date"`
	Name       string     `json:"name"`
	Phone      string     `json:"phone"`
	CreatedAt  time.Time  `json:"created_at"`
	CheckedAt  *time.Time `json:"checked_at"`
	Gate       string     `json:"gate"`
	RevokedAt  *time.Time `json:"revoked_at"`
	Revoked    bool       `json:"revoked"`
	Status     string     `json:"status"`
}

type DirectoryAttendeeDetail struct {
	Email         string                  `json:"email"`
	Name          string                  `json:"name"`
	Phone         string                  `json:"phone"`
	Registrations []DirectoryRegistration `json:"registrations"`
}
