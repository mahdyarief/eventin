package repositories

import (
	"testing"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func TestEffectiveWaitlistOfferHours(t *testing.T) {
	cases := []struct {
		name  string
		input int
		want  int
	}{
		{name: "zero defaults to 24", input: 0, want: models.DefaultWaitlistOfferHours},
		{name: "negative defaults to 24", input: -5, want: models.DefaultWaitlistOfferHours},
		{name: "above max defaults to 24", input: 200, want: models.DefaultWaitlistOfferHours},
		{name: "valid min", input: 1, want: 1},
		{name: "valid custom", input: 12, want: 12},
		{name: "valid max", input: 168, want: 168},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := effectiveWaitlistOfferHours(tc.input); got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestValidateWaitlistClaimState(t *testing.T) {
	if err := validateWaitlistClaimState(models.WaitlistStatusOffered, false); err != nil {
		t.Fatalf("active offer should be claimable, got %v", err)
	}

	cases := []struct {
		name    string
		status  string
		expired bool
	}{
		{name: "offered but expired", status: models.WaitlistStatusOffered, expired: true},
		{name: "already claimed", status: models.WaitlistStatusClaimed, expired: false},
		{name: "already expired", status: models.WaitlistStatusExpired, expired: false},
		{name: "cancelled", status: models.WaitlistStatusCancelled, expired: false},
		{name: "still waiting", status: models.WaitlistStatusWaiting, expired: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateWaitlistClaimState(tc.status, tc.expired)
			if err == nil {
				t.Fatal("expected conflict error, got nil")
			}
			if status, _ := apperr.From(err); status != 409 {
				t.Fatalf("expected 409, got %d", status)
			}
		})
	}
}

func TestNewWaitlistClaimToken(t *testing.T) {
	t1, err := newWaitlistClaimToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t2, err := newWaitlistClaimToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(t1) != 43 {
		t.Fatalf("expected 43-char base64url token, got len %d", len(t1))
	}
	if t1 == t2 {
		t.Fatal("expected unique tokens")
	}
}
