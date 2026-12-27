package mapsurl

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "empty", input: "", want: ""},
		{name: "whitespace only", input: "   \t  ", want: ""},
		{
			name:  "maps.app.goo.gl",
			input: "  https://maps.app.goo.gl/abc123XYZ  ",
			want:  "https://maps.app.goo.gl/abc123XYZ",
		},
		{
			name:  "maps.google.com",
			input: "https://maps.google.com/?q=-6.200000,106.816666",
			want:  "https://maps.google.com/?q=-6.200000,106.816666",
		},
		{
			name:  "maps.google.co.id",
			input: "https://maps.google.co.id/maps?q=masjid",
			want:  "https://maps.google.co.id/maps?q=masjid",
		},
		{
			name:  "www.google.com/maps",
			input: "https://www.google.com/maps/place/Masjid+Istiqlal",
			want:  "https://www.google.com/maps/place/Masjid+Istiqlal",
		},
		{
			name:  "google.co.id/maps",
			input: "https://google.co.id/maps/@-6.1702,106.8314,17z",
			want:  "https://google.co.id/maps/@-6.1702,106.8314,17z",
		},
		{
			name:  "goo.gl/maps",
			input: "https://goo.gl/maps/xyz789",
			want:  "https://goo.gl/maps/xyz789",
		},
		{name: "reject http", input: "http://maps.google.com/?q=test", wantErr: ErrInvalid},
		{name: "reject javascript", input: "javascript:alert(1)", wantErr: ErrInvalid},
		{name: "reject data", input: "data:text/html,<script>alert(1)</script>", wantErr: ErrInvalid},
		{name: "reject spoofed host", input: "https://maps.google.com.evil.com/maps", wantErr: ErrInvalid},
		{name: "reject google non-maps path", input: "https://www.google.com/search?q=maps", wantErr: ErrInvalid},
		{name: "reject goo.gl non-maps path", input: "https://goo.gl/other", wantErr: ErrInvalid},
		{name: "reject maps prefix spoof", input: "https://www.google.com/mapsish", wantErr: ErrInvalid},
		{name: "reject userinfo", input: "https://user:pass@maps.google.com/", wantErr: ErrInvalid},
		{name: "reject custom port", input: "https://maps.google.com:8443/", wantErr: ErrInvalid},
		{
			name:    "reject too long",
			input:   "https://maps.google.com/?q=" + strings.Repeat("a", MaxURLLength),
			wantErr: ErrTooLong,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Normalize(tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Normalize(%q) err = %v, want %v", tc.input, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("Normalize(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
