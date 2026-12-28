package models

import (
	"strings"
	"time"
)

// NormalizeMaterialAccessPolicy normalizes and validates an access_policy value.
func NormalizeMaterialAccessPolicy(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case MaterialAccessPublic:
		return MaterialAccessPublic, true
	case MaterialAccessAttended:
		return MaterialAccessAttended, true
	case MaterialAccessCatchUp:
		return MaterialAccessCatchUp, true
	default:
		return "", false
	}
}

// IsEventCompleted reports whether a series meeting is explicitly finished.
func IsEventCompleted(status string, completedAt *time.Time) bool {
	return status == EventStatusArchived || completedAt != nil
}

// ComputeSeriesProgress computes the single-source-of-truth progress struct
// using the existing exact integer helpers from models/series.go.
func ComputeSeriesProgress(attended, total, completed, thresholdPercent int, certEnabled bool) SeriesProgress {
	progress := SeriesProgress{
		AttendedCount:      attended,
		TotalSessions:      total,
		CompletedCount:     completed,
		ThresholdPercent:   thresholdPercent,
		CertificateEnabled: certEnabled,
	}
	if total <= 0 {
		return progress
	}
	pct := ComputeAttendancePercent(attended, total)
	required := RequiredSessionsForCertificate(total, thresholdPercent)
	remaining := required - attended
	if remaining < 0 {
		remaining = 0
	}
	progress.AttendancePercent = &pct
	progress.RequiredSessions = required
	progress.Remaining = remaining
	progress.Eligible = certEnabled && IsEligibleForCertificate(attended, total, thresholdPercent)
	return progress
}

// ResolvePublicMeetingPhase derives the public lifecycle phase from event status,
// start time, and explicit completion marker.
func ResolvePublicMeetingPhase(status string, startsAt time.Time, completedAt *time.Time, now time.Time) string {
	switch {
	case status == EventStatusCancelled:
		return SeriesPhaseCancelled
	case IsEventCompleted(status, completedAt):
		return SeriesPhaseCompleted
	case now.Before(startsAt):
		return SeriesPhaseUpcoming
	default:
		return SeriesPhaseOngoing
	}
}

// ResolvePublicRegistrationState separates registration availability from phase.
func ResolvePublicRegistrationState(
	status string,
	opensAt, closesAt, now time.Time,
	registered, waitlistOffered, capacity int,
) (string, string) {
	if status == EventStatusCancelled {
		return RegistrationStateCancelled, ReasonCancelledEvent
	}
	if status != EventStatusPublished {
		return RegistrationStateClosed, ReasonRegistrationClosed
	}
	if now.Before(opensAt) {
		return RegistrationStateNotOpen, ReasonRegistrationNotOpen
	}
	if !now.Before(closesAt) {
		return RegistrationStateClosed, ReasonRegistrationClosed
	}
	if capacity > 0 && registered+waitlistOffered >= capacity {
		return RegistrationStateFull, ReasonEventFull
	}
	return RegistrationStateOpen, ReasonRegistrationOpen
}

// MaterialAccessCheckInput holds the server-derived facts used to evaluate material access.
type MaterialAccessCheckInput struct {
	Policy                        string
	EventStatus                   string
	EventIsPrivate                bool
	EventCompleted                bool
	InSeries                      bool
	InPublicSeries                bool
	IsAuthenticated               bool
	HasValidAttendance            bool
	HasActiveApprovedTicketSeries bool
	TargetRegistrationState       string
	IdentityConflict              bool
}

// MaterialAccessDecision reports whether a material may be opened and why.
type MaterialAccessDecision struct {
	Allowed bool
	Reason  string
}

// EvaluateMaterialAccess enforces the unified access policy table for public and member routes.
func EvaluateMaterialAccess(in MaterialAccessCheckInput) MaterialAccessDecision {
	if in.IdentityConflict {
		return MaterialAccessDecision{Allowed: false, Reason: ReasonIdentityConflict}
	}
	if in.EventStatus == EventStatusDraft {
		return MaterialAccessDecision{Allowed: false, Reason: ReasonDraftEvent}
	}
	if in.EventStatus == EventStatusCancelled {
		return MaterialAccessDecision{Allowed: false, Reason: ReasonCancelledEvent}
	}
	if in.EventIsPrivate {
		if in.HasValidAttendance {
			return MaterialAccessDecision{Allowed: true, Reason: ReasonAttended}
		}
		return MaterialAccessDecision{Allowed: false, Reason: ReasonPrivateEvent}
	}

	policy, ok := NormalizeMaterialAccessPolicy(in.Policy)
	if !ok {
		policy = MaterialAccessAttended
	}
	if !in.InSeries {
		policy = MaterialAccessAttended
	}

	switch policy {
	case MaterialAccessPublic:
		return evaluatePublicPolicy(in)
	case MaterialAccessCatchUp:
		return evaluateCatchUpPolicy(in)
	default:
		return evaluateAttendedPolicy(in)
	}
}

func evaluatePublicPolicy(in MaterialAccessCheckInput) MaterialAccessDecision {
	if !in.InPublicSeries && !in.IsAuthenticated {
		return MaterialAccessDecision{Allowed: false, Reason: ReasonRequiresLogin}
	}
	return MaterialAccessDecision{Allowed: true, Reason: ReasonPublicOpen}
}

func evaluateAttendedPolicy(in MaterialAccessCheckInput) MaterialAccessDecision {
	if in.HasValidAttendance {
		return MaterialAccessDecision{Allowed: true, Reason: ReasonAttended}
	}
	return MaterialAccessDecision{Allowed: false, Reason: ReasonRequiresAttendance}
}

func evaluateCatchUpPolicy(in MaterialAccessCheckInput) MaterialAccessDecision {
	if in.HasValidAttendance {
		return MaterialAccessDecision{Allowed: true, Reason: ReasonAttended}
	}
	if !in.IsAuthenticated {
		return MaterialAccessDecision{Allowed: false, Reason: ReasonRequiresLogin}
	}
	if !in.EventCompleted {
		return MaterialAccessDecision{Allowed: false, Reason: ReasonNotCompleted}
	}
	if blocked, reason := isBlockedTargetRegistration(in.TargetRegistrationState); blocked {
		return MaterialAccessDecision{Allowed: false, Reason: reason}
	}
	if !in.HasActiveApprovedTicketSeries {
		return MaterialAccessDecision{Allowed: false, Reason: ReasonRequiresActiveRegistration}
	}
	return MaterialAccessDecision{Allowed: true, Reason: ReasonCatchUpAllowed}
}

func isBlockedTargetRegistration(state string) (bool, string) {
	switch state {
	case RegistrationStatePending:
		return true, ReasonRegistrationPending
	case RegistrationStateRejected:
		return true, ReasonRegistrationRejected
	case RegistrationStateCancelled:
		return true, ReasonRegistrationCancelled
	case RegistrationStateRevoked:
		return true, ReasonTicketRevoked
	default:
		return false, ""
	}
}

// MemberCellInput describes the best registration state and event metadata for one cell.
type MemberCellInput struct {
	EventStatus       string
	StartsAt          time.Time
	CompletedAt       *time.Time
	Now               time.Time
	HasValidAttended  bool
	OnlyCancelledReg  bool
	RegistrationState string
}

// ResolveMemberCellStatus applies the spec's exact top-down priority table.
func ResolveMemberCellStatus(in MemberCellInput) (status, regState, reason string) {
	regState = in.RegistrationState
	if regState == "" {
		regState = RegistrationStateNone
	}
	switch {
	case in.EventStatus == EventStatusDraft:
		return CellStatusDraft, regState, ReasonDraftEvent
	case in.EventStatus == EventStatusCancelled:
		return CellStatusCancelledEvent, regState, ReasonCancelledEvent
	case in.HasValidAttended:
		return CellStatusAttended, regState, ReasonAttended
	case in.OnlyCancelledReg:
		return CellStatusCancelledRegistration, regState, cancelledReason(regState)
	case IsEventCompleted(in.EventStatus, in.CompletedAt):
		return CellStatusMissed, regState, missedReason(regState)
	case in.Now.Before(in.StartsAt):
		return CellStatusUpcoming, regState, ReasonRegistrationOpen
	default:
		return CellStatusOngoing, regState, ReasonNoCheckIn
	}
}

func cancelledReason(regState string) string {
	if regState == RegistrationStateRevoked {
		return ReasonTicketRevoked
	}
	return ReasonRegistrationCancelled
}

func missedReason(regState string) string {
	switch regState {
	case RegistrationStatePending:
		return ReasonRegistrationPending
	case RegistrationStateRejected:
		return ReasonRegistrationRejected
	case RegistrationStateNone:
		return ReasonNotRegistered
	default:
		return ReasonNoCheckIn
	}
}
