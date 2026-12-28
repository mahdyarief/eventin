package repositories

import (
	"errors"
	"testing"
	"time"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func TestTicketChangeBlockers(t *testing.T) {
	now := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	active := ticketState{approvalStatus: models.ApprovalStatusApproved, eventStatus: "published", startsAt: now.Add(time.Hour)}
	with := func(edit func(*ticketState)) ticketState {
		s := active
		edit(&s)
		return s
	}
	revoked := with(func(s *ticketState) { s.revoked = true })
	cases := []struct {
		name    string
		check   func(ticketState, time.Time) error
		state   ticketState
		allowed bool
	}{
		{"transfer active ticket", transferBlocker, active, true},
		{"transfer checked-in ticket", transferBlocker, with(func(s *ticketState) { s.checkedIn = true }), false},
		{"transfer revoked ticket", transferBlocker, revoked, false},
		{"transfer cancelled ticket", transferBlocker, with(func(s *ticketState) { s.cancelled = true }), false},
		{"transfer pending approval", transferBlocker, with(func(s *ticketState) { s.approvalStatus = models.ApprovalStatusPending }), false},
		{"transfer in closed event", transferBlocker, with(func(s *ticketState) { s.eventStatus = "closed" }), false},
		{"transfer after start", transferBlocker, with(func(s *ticketState) { s.startsAt = now }), false},
		{"restore active ticket", restoreBlocker, active, false},
		{"restore revoked ticket", restoreBlocker, revoked, true},
		{"restore cancelled ticket", restoreBlocker, with(func(s *ticketState) { s.cancelled = true }), true},
		{"restore in closed event", restoreBlocker, with(func(s *ticketState) { s.revoked, s.eventStatus = true, "closed" }), true},
		{"restore in cancelled event", restoreBlocker, with(func(s *ticketState) { s.revoked, s.eventStatus = true, "cancelled" }), false},
		{"restore after start", restoreBlocker, with(func(s *ticketState) { s.revoked, s.startsAt = true, now.Add(-time.Minute) }), false},
	}
	for _, tc := range cases {
		err := tc.check(tc.state, now)
		if tc.allowed != (err == nil) {
			t.Errorf("%s: err=%v, allowed=%v", tc.name, err, tc.allowed)
		}
		var appErr *apperr.Error
		if err != nil && (!errors.As(err, &appErr) || appErr.Kind != apperr.KindConflict) {
			t.Errorf("%s: want a 409, got %v", tc.name, err)
		}
	}
}
