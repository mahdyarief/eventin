package middlewares

import (
	"errors"
	"strings"
	"testing"
)

func TestRedactPII(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantGone []string
		wantKeep []string
	}{
		{
			name:     "email",
			input:    "failed sending ticket to Ahmad.Fulan@Example.co.id",
			wantGone: []string{"Ahmad.Fulan@Example.co.id"},
			wantKeep: []string{"[redacted-email]"},
		},
		{
			name:     "phone formats",
			input:    "contact +62 812-3456-7890 or 081234567890 on 2026-12-28",
			wantGone: []string{"+62 812-3456-7890", "081234567890"},
			wantKeep: []string{"[redacted-phone]", "2026-12-28"},
		},
		{
			name:     "ticket and qr tokens",
			input:    "scan failed qr_token=ev1_abcDEF123456 ticket_code:TKT987654",
			wantGone: []string{"ev1_abcDEF123456", "TKT987654"},
			wantKeep: []string{"qr_token=[redacted-token]", "ticket_code:[redacted-token]"},
		},
		{
			name:     "bearer jwt",
			input:    "Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjMifQ.signatureXYZ",
			wantGone: []string{"eyJhbGciOiJIUzI1NiJ9", "signatureXYZ"},
			wantKeep: []string{"[redacted-token]"},
		},
		{
			name:     "private url with sensitive query",
			input:    "open https://eventin.test/tickets/pdf?token=secret123&sig=xyz987",
			wantGone: []string{"secret123", "xyz987"},
			wantKeep: []string{"https://eventin.test/tickets/pdf?[redacted-url]"},
		},
		{
			name:     "private material file path",
			input:    "download /api/v1/events/evt-1/materials/mat-9/file?token=abc",
			wantGone: []string{"mat-9", "token=abc"},
			wantKeep: []string{"[redacted-private-url]"},
		},
		{
			name:     "empty string",
			input:    "",
			wantKeep: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := RedactPII(tc.input)
			for _, bad := range tc.wantGone {
				if strings.Contains(got, bad) {
					t.Errorf("RedactPII(%q) leaked %q in %q", tc.input, bad, got)
				}
			}
			for _, good := range tc.wantKeep {
				if !strings.Contains(got, good) {
					t.Errorf("RedactPII(%q) missing %q in %q", tc.input, good, got)
				}
			}
		})
	}
}

func TestRedactError(t *testing.T) {
	if got := RedactError(nil); got != "" {
		t.Fatalf("RedactError(nil) = %q, want empty", got)
	}

	err := errors.New("lookup failed for user@example.org token=abc12345")
	got := RedactError(err)
	if strings.Contains(got, "user@example.org") || strings.Contains(got, "abc12345") {
		t.Fatalf("RedactError leaked PII: %q", got)
	}
	if !strings.Contains(got, "[redacted-email]") || !strings.Contains(got, "[redacted-token]") {
		t.Fatalf("RedactError missing placeholders: %q", got)
	}
}
