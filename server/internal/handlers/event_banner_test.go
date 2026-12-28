package handlers

import (
	"bytes"
	"strings"
	"testing"

	"eventin/internal/lib/eventcustom"
)

func TestDetectBannerType(t *testing.T) {
	pngHeader := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0, 0, 0, 0}
	jpgHeader := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}
	webpHeader := []byte{'R', 'I', 'F', 'F', 0x24, 0, 0, 0, 'W', 'E', 'B', 'P', 'V', 'P', '8', ' '}

	for _, tc := range []struct {
		name    string
		raw     []byte
		wantExt string
		wantErr bool
	}{
		{"png", pngHeader, ".png", false},
		{"jpeg", jpgHeader, ".jpg", false},
		{"webp", webpHeader, ".webp", false},
		{"empty rejected", nil, "", true},
		{"svg rejected", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), "", true},
		{"html rejected", []byte(`<html><body>hi</body></html>`), "", true},
		{"plain text rejected", []byte("not an image"), "", true},
		{"oversized rejected", bytes.Repeat(pngHeader, maxBannerBytes/len(pngHeader)+1), "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ext, _, err := detectBannerType(tc.raw)
			if (err != nil) != tc.wantErr {
				t.Fatalf("detectBannerType() err = %v, wantErr = %v", err, tc.wantErr)
			}
			if ext != tc.wantExt {
				t.Fatalf("detectBannerType() ext = %q, want %q", ext, tc.wantExt)
			}
		})
	}
}

func TestBannerURL(t *testing.T) {
	valid := "123e4567-e89b-12d3-a456-426614174000.webp"
	for _, tc := range []struct {
		name string
		file string
		want string
	}{
		{"valid webp", valid, eventcustom.BannerURLPrefix + valid},
		{"empty", "", ""},
		{"traversal rejected", "../" + valid, ""},
		{"svg ext rejected", strings.Replace(valid, ".webp", ".svg", 1), ""},
		{"uppercase rejected", strings.ToUpper(valid), ""},
		{"arbitrary filename rejected", "poster.png", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := eventcustom.BannerURL(tc.file); got != tc.want {
				t.Fatalf("eventcustom.BannerURL(%q) = %q, want %q", tc.file, got, tc.want)
			}
		})
	}
}
