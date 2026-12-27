package handlers

import (
	"encoding/base64"
	"strings"
	"testing"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func validTestToken(seed byte) string {
	var raw [32]byte
	for i := range raw {
		raw[i] = seed + byte(i)
	}
	return base64.RawURLEncoding.EncodeToString(raw[:])
}

func TestValidateTicketToken(t *testing.T) {
	if err := validateTicketToken(validTestToken(7)); err != nil {
		t.Fatalf("expected valid token, got %v", err)
	}
	for _, tc := range []struct {
		name  string
		token string
	}{
		{name: "empty", token: ""},
		{name: "short", token: "abc"},
		{name: "invalid base64", token: strings.Repeat("!", 43)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateTicketToken(tc.token)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if status, _ := apperr.From(err); status != 400 {
				t.Fatalf("expected 400, got %d", status)
			}
		})
	}
}

func TestValidateRSVPRequest(t *testing.T) {
	token := validTestToken(1)

	got, err := validateRSVPRequest(token, " Attending ")
	if err != nil || got != models.RSVPStatusAttending {
		t.Fatalf("expected attending, got %q err=%v", got, err)
	}

	got, err = validateRSVPRequest(token, "not_attending")
	if err != nil || got != models.RSVPStatusNotAttending {
		t.Fatalf("expected not_attending, got %q err=%v", got, err)
	}

	if _, err := validateRSVPRequest("bad", "attending"); err == nil {
		t.Fatal("expected error for invalid token")
	}
	if _, err := validateRSVPRequest(token, "pending"); err == nil {
		t.Fatal("expected error for pending status")
	}
}
