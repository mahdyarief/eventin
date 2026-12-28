package models

import (
	"testing"
	"time"
)

func TestComputeSeriesProgressPortal(t *testing.T) {
	t.Run("spec example 2 of 4 at 75%", func(t *testing.T) {
		got := ComputeSeriesProgress(2, 4, 3, 75, true)
		if got.AttendancePercent == nil || *got.AttendancePercent != 50 {
			t.Fatalf("attendance_percent = %v, want 50", got.AttendancePercent)
		}
		if got.RequiredSessions != 3 || got.Remaining != 1 || got.Eligible {
			t.Fatalf("unexpected progress: %+v", got)
		}
	})

	t.Run("spec example after P4 attended 3 of 4", func(t *testing.T) {
		got := ComputeSeriesProgress(3, 4, 4, 75, true)
		if got.AttendancePercent == nil || *got.AttendancePercent != 75 {
			t.Fatalf("attendance_percent = %v, want 75", got.AttendancePercent)
		}
		if got.Remaining != 0 || !got.Eligible {
			t.Fatalf("expected eligible with 0 remaining: %+v", got)
		}
	})

	t.Run("certificate disabled prevents eligibility", func(t *testing.T) {
		got := ComputeSeriesProgress(4, 4, 4, 75, false)
		if got.Eligible {
			t.Fatalf("expected ineligible when certificate_enabled is false: %+v", got)
		}
	})

	t.Run("zero total sessions returns nil percent", func(t *testing.T) {
		got := ComputeSeriesProgress(0, 0, 0, 75, true)
		if got.AttendancePercent != nil || got.Eligible || got.RequiredSessions != 0 || got.Remaining != 0 {
			t.Fatalf("unexpected zero progress: %+v", got)
		}
	})
}

func TestEvaluateMaterialAccess(t *testing.T) {
	cases := []struct {
		name       string
		in         MaterialAccessCheckInput
		wantAllow  bool
		wantReason string
	}{
		{
			name:       "identity conflict blocks access",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessPublic, EventStatus: EventStatusPublished, InSeries: true, InPublicSeries: true, IdentityConflict: true},
			wantAllow:  false,
			wantReason: ReasonIdentityConflict,
		},
		{
			name:       "draft event closes access",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessPublic, EventStatus: EventStatusDraft, InSeries: true, InPublicSeries: true},
			wantAllow:  false,
			wantReason: ReasonDraftEvent,
		},
		{
			name:       "cancelled event closes access",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessPublic, EventStatus: EventStatusCancelled, InSeries: true, InPublicSeries: true, HasValidAttendance: true},
			wantAllow:  false,
			wantReason: ReasonCancelledEvent,
		},
		{
			name:       "private event denies public policy without attendance",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessPublic, EventStatus: EventStatusPublished, EventIsPrivate: true, InSeries: true, InPublicSeries: true, IsAuthenticated: true, HasActiveApprovedTicketSeries: true},
			wantAllow:  false,
			wantReason: ReasonPrivateEvent,
		},
		{
			name:       "private event allows valid attendee",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessAttended, EventStatus: EventStatusPublished, EventIsPrivate: true, InSeries: true, HasValidAttendance: true},
			wantAllow:  true,
			wantReason: ReasonAttended,
		},
		{
			name:       "public material open to anonymous on public series",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessPublic, EventStatus: EventStatusPublished, InSeries: true, InPublicSeries: true},
			wantAllow:  true,
			wantReason: ReasonPublicOpen,
		},
		{
			name:       "public material on hidden series requires login",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessPublic, EventStatus: EventStatusPublished, InSeries: true, InPublicSeries: false},
			wantAllow:  false,
			wantReason: ReasonRequiresLogin,
		},
		{
			name:       "non-series event forces attended even if policy is catch_up",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessCatchUp, EventStatus: EventStatusArchived, InSeries: false, EventCompleted: true, IsAuthenticated: true, HasActiveApprovedTicketSeries: true},
			wantAllow:  false,
			wantReason: ReasonRequiresAttendance,
		},
		{
			name:       "catch_up allows missed completed event with active approved ticket in series",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessCatchUp, EventStatus: EventStatusClosed, EventCompleted: true, InSeries: true, IsAuthenticated: true, HasActiveApprovedTicketSeries: true, TargetRegistrationState: RegistrationStateNone},
			wantAllow:  true,
			wantReason: ReasonCatchUpAllowed,
		},
		{
			name:       "catch_up denies before completion",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessCatchUp, EventStatus: EventStatusPublished, EventCompleted: false, InSeries: true, IsAuthenticated: true, HasActiveApprovedTicketSeries: true},
			wantAllow:  false,
			wantReason: ReasonNotCompleted,
		},
		{
			name:       "catch_up denies pending target registration",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessCatchUp, EventStatus: EventStatusArchived, EventCompleted: true, InSeries: true, IsAuthenticated: true, HasActiveApprovedTicketSeries: true, TargetRegistrationState: RegistrationStatePending},
			wantAllow:  false,
			wantReason: ReasonRegistrationPending,
		},
		{
			name:       "catch_up denies revoked ticket",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessCatchUp, EventStatus: EventStatusArchived, EventCompleted: true, InSeries: true, IsAuthenticated: true, HasActiveApprovedTicketSeries: true, TargetRegistrationState: RegistrationStateRevoked},
			wantAllow:  false,
			wantReason: ReasonTicketRevoked,
		},
		{
			name:       "catch_up denies cancelled registration",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessCatchUp, EventStatus: EventStatusArchived, EventCompleted: true, InSeries: true, IsAuthenticated: true, HasActiveApprovedTicketSeries: true, TargetRegistrationState: RegistrationStateCancelled},
			wantAllow:  false,
			wantReason: ReasonRegistrationCancelled,
		},
		{
			name:       "catch_up denies without active ticket in series",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessCatchUp, EventStatus: EventStatusArchived, EventCompleted: true, InSeries: true, IsAuthenticated: true, HasActiveApprovedTicketSeries: false},
			wantAllow:  false,
			wantReason: ReasonRequiresActiveRegistration,
		},
		{
			name:       "catch_up denies anonymous caller",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessCatchUp, EventStatus: EventStatusArchived, EventCompleted: true, InSeries: true, IsAuthenticated: false, HasActiveApprovedTicketSeries: true},
			wantAllow:  false,
			wantReason: ReasonRequiresLogin,
		},
		{
			name:       "attended denies without check-in proof",
			in:         MaterialAccessCheckInput{Policy: MaterialAccessAttended, EventStatus: EventStatusArchived, EventCompleted: true, InSeries: true, IsAuthenticated: true, HasActiveApprovedTicketSeries: true},
			wantAllow:  false,
			wantReason: ReasonRequiresAttendance,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EvaluateMaterialAccess(tc.in)
			if got.Allowed != tc.wantAllow || got.Reason != tc.wantReason {
				t.Fatalf("got %+v, want allowed=%v reason=%q", got, tc.wantAllow, tc.wantReason)
			}
		})
	}
}

func TestResolvePublicPhaseAndRegistration(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	completedAt := now.Add(-time.Hour)

	if got := ResolvePublicMeetingPhase(EventStatusCancelled, now.Add(time.Hour), nil, now); got != SeriesPhaseCancelled {
		t.Fatalf("cancelled phase = %q", got)
	}
	if got := ResolvePublicMeetingPhase(EventStatusClosed, now.Add(-2*time.Hour), &completedAt, now); got != SeriesPhaseCompleted {
		t.Fatalf("completed phase = %q", got)
	}
	if got := ResolvePublicMeetingPhase(EventStatusPublished, now.Add(time.Hour), nil, now); got != SeriesPhaseUpcoming {
		t.Fatalf("upcoming phase = %q", got)
	}
	if got := ResolvePublicMeetingPhase(EventStatusPublished, now.Add(-time.Hour), nil, now); got != SeriesPhaseOngoing {
		t.Fatalf("ongoing phase = %q", got)
	}

	state, reason := ResolvePublicRegistrationState(EventStatusPublished, now.Add(-time.Hour), now.Add(time.Hour), now, 10, 0, 10)
	if state != RegistrationStateFull || reason != ReasonEventFull {
		t.Fatalf("full state = %q/%q", state, reason)
	}
	state, reason = ResolvePublicRegistrationState(EventStatusPublished, now.Add(-time.Hour), now.Add(time.Hour), now, 5, 0, 10)
	if state != RegistrationStateOpen || reason != ReasonRegistrationOpen {
		t.Fatalf("open state = %q/%q", state, reason)
	}
	state, reason = ResolvePublicRegistrationState(EventStatusPublished, now.Add(time.Hour), now.Add(2*time.Hour), now, 0, 0, 10)
	if state != RegistrationStateNotOpen || reason != ReasonRegistrationNotOpen {
		t.Fatalf("not_open state = %q/%q", state, reason)
	}
	state, reason = ResolvePublicRegistrationState(EventStatusClosed, now.Add(-2*time.Hour), now.Add(-time.Hour), now, 0, 0, 10)
	if state != RegistrationStateClosed || reason != ReasonRegistrationClosed {
		t.Fatalf("closed state = %q/%q", state, reason)
	}
}

func TestResolveMemberCellStatusPriority(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	done := now.Add(-time.Hour)

	if st, _, _ := ResolveMemberCellStatus(MemberCellInput{EventStatus: EventStatusDraft, HasValidAttended: true, Now: now}); st != CellStatusDraft {
		t.Fatalf("draft priority failed: %q", st)
	}
	if st, _, _ := ResolveMemberCellStatus(MemberCellInput{EventStatus: EventStatusCancelled, HasValidAttended: true, Now: now}); st != CellStatusCancelledEvent {
		t.Fatalf("cancelled_event priority failed: %q", st)
	}
	if st, _, _ := ResolveMemberCellStatus(MemberCellInput{EventStatus: EventStatusArchived, HasValidAttended: true, OnlyCancelledReg: true, CompletedAt: &done, Now: now}); st != CellStatusAttended {
		t.Fatalf("attended priority failed: %q", st)
	}
	if st, _, r := ResolveMemberCellStatus(MemberCellInput{EventStatus: EventStatusArchived, OnlyCancelledReg: true, RegistrationState: RegistrationStateRevoked, CompletedAt: &done, Now: now}); st != CellStatusCancelledRegistration || r != ReasonTicketRevoked {
		t.Fatalf("cancelled_registration priority failed: %q/%q", st, r)
	}
	if st, _, r := ResolveMemberCellStatus(MemberCellInput{EventStatus: EventStatusClosed, CompletedAt: &done, RegistrationState: RegistrationStateNone, Now: now}); st != CellStatusMissed || r != ReasonNotRegistered {
		t.Fatalf("missed priority failed: %q/%q", st, r)
	}
	if st, _, _ := ResolveMemberCellStatus(MemberCellInput{EventStatus: EventStatusPublished, StartsAt: now.Add(time.Hour), Now: now}); st != CellStatusUpcoming {
		t.Fatalf("upcoming priority failed: %q", st)
	}
	if st, _, _ := ResolveMemberCellStatus(MemberCellInput{EventStatus: EventStatusPublished, StartsAt: now.Add(-time.Hour), Now: now}); st != CellStatusOngoing {
		t.Fatalf("ongoing priority failed: %q", st)
	}
}

func TestComputeSeatAvailability(t *testing.T) {
	cases := []struct {
		name            string
		capacity        int
		registered      int
		waitlistOffered int
		wantBookable    int
	}{
		{"available seats exclude active offers", 10, 6, 2, 2},
		{"full when registered plus offers hits capacity", 10, 7, 3, 0},
		{"clamps negative bookable to zero", 10, 9, 4, 0},
		{"ignores negative counts defensively", 10, -2, -1, 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeSeatAvailability(tc.capacity, tc.registered, tc.waitlistOffered)
			if got.Bookable != tc.wantBookable {
				t.Fatalf("Bookable = %d, want %d (%+v)", got.Bookable, tc.wantBookable, got)
			}
		})
	}
}

func TestResolveSeriesEffectiveVisibility(t *testing.T) {
	cases := []struct {
		name               string
		isPublic           bool
		hasNonDraftPrivate bool
		wantVis            string
		wantReason         string
	}{
		{"public without private meetings", true, false, SeriesVisibilityPublic, SeriesVisibilityReasonPublic},
		{"hidden by admin toggle", false, false, SeriesVisibilityHidden, SeriesVisibilityReasonDisabled},
		{"hidden by admin toggle even with private meeting", false, true, SeriesVisibilityHidden, SeriesVisibilityReasonDisabled},
		{"auto hidden when non-draft meeting is private", true, true, SeriesVisibilityHidden, SeriesVisibilityReasonHasPrivateMeeting},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vis, reason := ResolveSeriesEffectiveVisibility(tc.isPublic, tc.hasNonDraftPrivate)
			if vis != tc.wantVis || reason != tc.wantReason {
				t.Fatalf("got (%q, %q), want (%q, %q)", vis, reason, tc.wantVis, tc.wantReason)
			}
		})
	}
}
