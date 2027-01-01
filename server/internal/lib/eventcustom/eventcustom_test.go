package eventcustom

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeThemeColor(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "empty", input: "   ", want: ""},
		{name: "lowercase", input: "#086451", want: "#086451"},
		{name: "uppercase normalized", input: " #0F5F73 ", want: "#0f5f73"},
		{name: "missing hash", input: "086451", wantErr: ErrInvalidThemeColor},
		{name: "short hex", input: "#086", wantErr: ErrInvalidThemeColor},
		{name: "invalid chars", input: "#08645z", wantErr: ErrInvalidThemeColor},
		{name: "css injection", input: "#086451;color:red", wantErr: ErrInvalidThemeColor},
		{name: "lightest readable gray", input: "#767676", want: "#767676"},
		{name: "just too light", input: "#777777", wantErr: ErrThemeColorTooLight},
		{name: "yellow", input: "#f5c542", wantErr: ErrThemeColorTooLight},
		{name: "white", input: "#ffffff", wantErr: ErrThemeColorTooLight},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeThemeColor(tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUsableThemeColorDropsRejectedColors(t *testing.T) {
	for input, want := range map[string]string{"#0F5F73": "#0f5f73", "#f5c542": "", "": ""} {
		if got := UsableThemeColor(input); got != want {
			t.Fatalf("UsableThemeColor(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNormalizeCTAText(t *testing.T) {
	got, err := NormalizeCTAText("  Daftar Kajian  ")
	if err != nil || got != "Daftar Kajian" {
		t.Fatalf("got (%q, %v), want (%q, nil)", got, err, "Daftar Kajian")
	}
	if _, err := NormalizeCTAText(strings.Repeat("a", MaxCTATextLength+1)); !errors.Is(err, ErrCTATextTooLong) {
		t.Fatalf("expected ErrCTATextTooLong, got %v", err)
	}
}

func TestNormalizeHTTPSURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "valid https", input: " https://example.com/panduan?a=1 ", want: "https://example.com/panduan?a=1"},
		{name: "empty", input: "", wantErr: ErrInvalidLinkURL},
		{name: "http rejected", input: "http://example.com", wantErr: ErrInvalidLinkURL},
		{name: "javascript rejected", input: "javascript:alert(1)", wantErr: ErrInvalidLinkURL},
		{name: "data rejected", input: "data:text/html,hi", wantErr: ErrInvalidLinkURL},
		{name: "credentials rejected", input: "https://user:pass@example.com", wantErr: ErrInvalidLinkURL},
		{name: "missing host", input: "https:///path", wantErr: ErrInvalidLinkURL},
		{name: "too long", input: "https://example.com/" + strings.Repeat("a", MaxLinkURLLength), wantErr: ErrLinkURLTooLong},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeHTTPSURL(tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNormalizeLinkLabel(t *testing.T) {
	got, err := NormalizeLinkLabel("  Buku Panduan  ")
	if err != nil || got != "Buku Panduan" {
		t.Fatalf("got (%q, %v), want (%q, nil)", got, err, "Buku Panduan")
	}
	if _, err := NormalizeLinkLabel("   "); !errors.Is(err, ErrInvalidLinkLabel) {
		t.Fatalf("expected ErrInvalidLinkLabel for empty, got %v", err)
	}
	if _, err := NormalizeLinkLabel(strings.Repeat("x", MaxLinkLabelLength+1)); !errors.Is(err, ErrInvalidLinkLabel) {
		t.Fatalf("expected ErrInvalidLinkLabel for long label, got %v", err)
	}
}

func TestNormalizeTicketHolderInfo(t *testing.T) {
	got, err := NormalizeTicketHolderInfo("  Parkir di sisi barat.\nTunjukkan QR.  ")
	if err != nil || got != "Parkir di sisi barat.\nTunjukkan QR." {
		t.Fatalf("got (%q, %v)", got, err)
	}
	if _, err := NormalizeTicketHolderInfo(strings.Repeat("x", MaxTicketHolderInfoLength+1)); !errors.Is(err, ErrTicketInfoTooLong) {
		t.Fatalf("expected ErrTicketInfoTooLong, got %v", err)
	}
}
