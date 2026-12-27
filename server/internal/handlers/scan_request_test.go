package handlers

import (
	"testing"

	"github.com/google/uuid"

	"eventin/internal/repositories"
)

func TestScanRequestID(t *testing.T) {
	id := uuid.New()
	for _, tc := range []struct {
		name    string
		key     string
		want    uuid.UUID
		invalid bool
	}{
		{"optional", "", uuid.Nil, false},
		{"valid", id.String(), id, false},
		{"invalid", "not-a-uuid", uuid.Nil, true},
		{"zero", uuid.Nil.String(), uuid.Nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := scanRequestID(tc.key)
			if got != tc.want || (err != nil) != tc.invalid {
				t.Fatalf("scanRequestID(%q) = %v, %v", tc.key, got, err)
			}
		})
	}
}

func TestParseCheckInCredential(t *testing.T) {
	regID := uuid.New()
	for _, tc := range []struct {
		name    string
		body    checkInBody
		invalid bool
		check   func(t *testing.T, s repositories.Scan)
	}{
		{
			name: "token only",
			body: checkInBody{Token: " abc ", Gate: " Gerbang A "},
			check: func(t *testing.T, s repositories.Scan) {
				if s.Token != "abc" || s.Gate != "Gerbang A" || s.RegistrationID != uuid.Nil {
					t.Fatalf("unexpected scan: %+v", s)
				}
			},
		},
		{
			name: "code normalized",
			body: checkInBody{Code: "ab-cd 1234"},
			check: func(t *testing.T, s repositories.Scan) {
				if s.Code != "ABCD1234" {
					t.Fatalf("expected normalized code ABCD1234, got %q", s.Code)
				}
			},
		},
		{
			name: "registration id only",
			body: checkInBody{RegistrationID: " " + regID.String() + " "},
			check: func(t *testing.T, s repositories.Scan) {
				if s.RegistrationID != regID {
					t.Fatalf("expected registration id %v, got %v", regID, s.RegistrationID)
				}
			},
		},
		{name: "none provided", body: checkInBody{}, invalid: true},
		{name: "token and code", body: checkInBody{Token: "t", Code: "c"}, invalid: true},
		{name: "code and registration id", body: checkInBody{Code: "c", RegistrationID: regID.String()}, invalid: true},
		{name: "token and registration id", body: checkInBody{Token: "t", RegistrationID: regID.String()}, invalid: true},
		{name: "invalid registration id", body: checkInBody{RegistrationID: "bukan-uuid"}, invalid: true},
		{name: "nil registration id", body: checkInBody{RegistrationID: uuid.Nil.String()}, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s repositories.Scan
			err := parseCheckInCredential(tc.body, &s)
			if (err != nil) != tc.invalid {
				t.Fatalf("parseCheckInCredential(%+v) err = %v, want invalid=%v", tc.body, err, tc.invalid)
			}
			if err == nil && tc.check != nil {
				tc.check(t, s)
			}
		})
	}
}
