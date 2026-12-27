package handlers

import (
	"reflect"
	"strings"
	"testing"

	"eventin/internal/models"
	"eventin/internal/repositories"
)

func TestNormalizeAttendeeStatus(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   string
		want    string
		invalid bool
	}{
		{"empty", "", "", false},
		{"all", "all", "", false},
		{"checked_in", "checked_in", repositories.AttendeeStatusCheckedIn, false},
		{"not_checked_in", " NOT_CHECKED_IN ", repositories.AttendeeStatusNotCheckedIn, false},
		{"revoked", "revoked", repositories.AttendeeStatusRevoked, false},
		{"pending", "pending", repositories.AttendeeStatusPending, false},
		{"rejected", "rejected", repositories.AttendeeStatusRejected, false},
		{"invalid", "unknown", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeAttendeeStatus(tc.input)
			if got != tc.want || (err != nil) != tc.invalid {
				t.Fatalf("normalizeAttendeeStatus(%q) = %q, %v", tc.input, got, err)
			}
		})
	}
}

func TestValidateRegistration(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   models.Registration
		want    models.Registration
		invalid bool
	}{
		{
			name:  "valid trims and lowercases email",
			input: models.Registration{Name: "  Amina  ", Email: "  Amina@Example.COM ", Phone: " 08123 "},
			want:  models.Registration{Name: "Amina", Email: "amina@example.com", Phone: "08123"},
		},
		{
			name:    "empty name",
			input:   models.Registration{Name: "   ", Email: "a@example.com"},
			invalid: true,
		},
		{
			name:    "overlong name",
			input:   models.Registration{Name: strings.Repeat("a", 151), Email: "a@example.com"},
			invalid: true,
		},
		{
			name:    "overlong phone",
			input:   models.Registration{Name: "Amina", Email: "a@example.com", Phone: strings.Repeat("1", 33)},
			invalid: true,
		},
		{
			name:    "invalid email",
			input:   models.Registration{Name: "Amina", Email: "not-an-email"},
			invalid: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.input
			err := validateRegistration(&got)
			if (err != nil) != tc.invalid {
				t.Fatalf("validateRegistration(%+v) err=%v, want invalid=%v", tc.input, err, tc.invalid)
			}
			if !tc.invalid && !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("validateRegistration(%+v) = %+v, want %+v", tc.input, got, tc.want)
			}
		})
	}
}
