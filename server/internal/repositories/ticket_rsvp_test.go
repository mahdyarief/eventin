package repositories

import (
	"strings"
	"testing"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func TestNormalizeRSVPStatus(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "attending trimmed uppercase", input: "  Attending  ", want: models.RSVPStatusAttending},
		{name: "not attending", input: "not_attending", want: models.RSVPStatusNotAttending},
		{name: "pending rejected", input: "pending", wantErr: true},
		{name: "empty rejected", input: "   ", wantErr: true},
		{name: "unknown rejected", input: "maybe", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeRSVPStatus(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got nil", tc.input)
				}
				if status, _ := apperr.From(err); status != 400 {
					t.Fatalf("expected 400, got %d", status)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestValidateRSVPUpdateState(t *testing.T) {
	if err := validateRSVPUpdateState(false, false, false); err != nil {
		t.Fatalf("active ticket should allow RSVP update, got %v", err)
	}
	for _, tc := range []struct {
		name      string
		checkedIn bool
		revoked   bool
		cancelled bool
	}{
		{name: "checked in", checkedIn: true},
		{name: "revoked", revoked: true},
		{name: "cancelled", cancelled: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateRSVPUpdateState(tc.checkedIn, tc.revoked, tc.cancelled)
			if err == nil {
				t.Fatal("expected conflict error, got nil")
			}
			if status, _ := apperr.From(err); status != 409 {
				t.Fatalf("expected 409, got %d", status)
			}
		})
	}
}

func TestValidateSelfCancelState(t *testing.T) {
	if err := validateSelfCancelState(false, false, false); err != nil {
		t.Fatalf("active ticket should allow self-cancel, got %v", err)
	}
	for _, tc := range []struct {
		name      string
		checkedIn bool
		revoked   bool
		cancelled bool
	}{
		{name: "checked in", checkedIn: true},
		{name: "revoked", revoked: true},
		{name: "already cancelled", cancelled: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateSelfCancelState(tc.checkedIn, tc.revoked, tc.cancelled)
			if err == nil {
				t.Fatal("expected conflict error, got nil")
			}
			if status, _ := apperr.From(err); status != 409 {
				t.Fatalf("expected 409, got %d", status)
			}
		})
	}
}

func TestLockTicketByTokenQueryIgnoresUndoneCheckin(t *testing.T) {
	if !strings.Contains(lockTicketByTokenQuery, "c.status <> 'undone'") {
		t.Fatalf("lockTicketByTokenQuery must ignore undone check-ins, got:\n%s", lockTicketByTokenQuery)
	}
}
