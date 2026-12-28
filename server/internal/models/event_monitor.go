package models

import (
	"time"

	"github.com/google/uuid"
)

type SessionMonitorStat struct {
	SessionID       *uuid.UUID `json:"session_id"`
	Title           string     `json:"title"`
	Gate            string     `json:"gate"`
	Capacity        *int       `json:"capacity"`
	Registered      int        `json:"registered"`
	WaitlistOffered int        `json:"waitlist_offered"`
	CheckedIn       int        `json:"checked_in"`
	CheckedOut      int        `json:"checked_out"`
	EverCheckedIn   int        `json:"ever_checked_in"`
	NotCheckedIn    int        `json:"not_checked_in"`
	RemainingQuota  *int       `json:"remaining_quota"`
	AttendanceRate  float64    `json:"attendance_rate"`
}

type GateMonitorStat struct {
	Gate            string `json:"gate"`
	CheckedIn       int    `json:"checked_in"`
	AcceptedScans   int    `json:"accepted_scans"`
	DuplicateScans  int    `json:"duplicate_scans"`
	RejectedScans   int    `json:"rejected_scans"`
	CheckedOutScans int    `json:"checked_out_scans"`
	TotalScans      int    `json:"total_scans"`
}

type StaffMonitorStat struct {
	UserID               uuid.UUID  `json:"user_id"`
	Email                string     `json:"email"`
	Role                 string     `json:"role"`
	AssignedGate         string     `json:"assigned_gate"`
	AssignedSessionID    *uuid.UUID `json:"assigned_session_id"`
	AssignedSessionTitle string     `json:"assigned_session_title"`
	CheckedIn            int        `json:"checked_in"`
	AcceptedScans        int        `json:"accepted_scans"`
	DuplicateScans       int        `json:"duplicate_scans"`
	RejectedScans        int        `json:"rejected_scans"`
	CheckedOutScans      int        `json:"checked_out_scans"`
	TotalScans           int        `json:"total_scans"`
	LastScanAt           *time.Time `json:"last_scan_at"`
}

type EventMonitor struct {
	EventID         uuid.UUID            `json:"event_id"`
	Timezone        string               `json:"timezone"`
	Capacity        int                  `json:"capacity"`
	Registered      int                  `json:"registered"`
	WaitlistOffered int                  `json:"waitlist_offered"`
	CheckedIn       int                  `json:"checked_in"`
	CheckedOut      int                  `json:"checked_out"`
	EverCheckedIn   int                  `json:"ever_checked_in"`
	NotCheckedIn    int                  `json:"not_checked_in"`
	RemainingQuota  int                  `json:"remaining_quota"`
	Bookable        int                  `json:"bookable"`
	AttendanceRate  float64              `json:"attendance_rate"`
	Sessions        []SessionMonitorStat `json:"sessions"`
	Gates           []GateMonitorStat    `json:"gates"`
	Staff           []StaffMonitorStat   `json:"staff"`
	GeneratedAt     time.Time            `json:"generated_at"`
}
