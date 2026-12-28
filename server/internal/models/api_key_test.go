package models

import (
	"testing"
	"time"
)

func TestAPIKeyProblem(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	cases := []struct {
		name     string
		key      APIKey
		required []string
		want     APIKeyProblem
	}{
		{"active with scope", APIKey{Scopes: []string{"events.read"}, ExpiresAt: &future}, []string{"events.read"}, ""},
		{"no scope required", APIKey{}, nil, ""},
		{"revoked", APIKey{RevokedAt: &past, Scopes: []string{"events.read"}}, []string{"events.read"}, APIKeyRevoked},
		{"expired", APIKey{ExpiresAt: &past}, nil, APIKeyExpired},
		{"expires exactly now", APIKey{ExpiresAt: &now}, nil, APIKeyExpired},
		{"missing scope", APIKey{Scopes: []string{"events.read"}}, []string{"events.read", "tickets.write"}, APIKeyMissingScope},
	}
	for _, tc := range cases {
		if got := tc.key.Problem(now, tc.required...); got != tc.want {
			t.Errorf("%s: Problem() = %q, want %q", tc.name, got, tc.want)
		}
	}
}
