package handlers

import (
	"strings"
	"testing"

	"eventin/internal/dtos"
)

func TestNormalizeSpeaker(t *testing.T) {
	t.Run("trims fields", func(t *testing.T) {
		got, err := normalizeSpeaker(dtos.SpeakerBody{
			Name:  "  Ustadz Ahmad  ",
			Title: "  Lc.  ",
			Bio:   "  Pengajar fiqih  ",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Name != "Ustadz Ahmad" || got.Title != "Lc." || got.Bio != "Pengajar fiqih" {
			t.Fatalf("unexpected result: %+v", got)
		}
	})

	t.Run("rejects empty name", func(t *testing.T) {
		if _, err := normalizeSpeaker(dtos.SpeakerBody{Name: "   "}); err == nil {
			t.Fatal("expected error for blank name")
		}
	})

	t.Run("rejects oversized fields", func(t *testing.T) {
		if _, err := normalizeSpeaker(dtos.SpeakerBody{Name: strings.Repeat("a", 251)}); err == nil {
			t.Fatal("expected error for long name")
		}
		if _, err := normalizeSpeaker(dtos.SpeakerBody{Name: "Valid", Title: strings.Repeat("a", 151)}); err == nil {
			t.Fatal("expected error for long title")
		}
		if _, err := normalizeSpeaker(dtos.SpeakerBody{Name: "Valid", Bio: strings.Repeat("a", 1001)}); err == nil {
			t.Fatal("expected error for long bio")
		}
	})
}

func TestNormalizeLocation(t *testing.T) {
	t.Run("accepts valid google maps link and trims fields", func(t *testing.T) {
		got, err := normalizeLocation(dtos.LocationBody{
			Name:        "  Masjid Raya  ",
			Address:     "  Jl. Merdeka No. 1  ",
			DefaultGate: "  Gerbang Utama  ",
			MapsURL:     "  https://maps.app.goo.gl/abc123  ",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Name != "Masjid Raya" || got.DefaultGate != "Gerbang Utama" || got.MapsURL != "https://maps.app.goo.gl/abc123" {
			t.Fatalf("unexpected result: %+v", got)
		}
	})

	t.Run("rejects empty name", func(t *testing.T) {
		if _, err := normalizeLocation(dtos.LocationBody{Name: "   "}); err == nil {
			t.Fatal("expected error for blank name")
		}
	})

	t.Run("rejects unsafe maps url", func(t *testing.T) {
		for _, raw := range []string{
			"javascript:alert(1)",
			"http://maps.google.com/?q=test",
			"https://evil.example/maps",
			"https://www.google.com/search?q=masjid",
		} {
			if _, err := normalizeLocation(dtos.LocationBody{Name: "Masjid", MapsURL: raw}); err == nil {
				t.Fatalf("expected error for maps url %q", raw)
			}
		}
	})

	t.Run("rejects oversized fields", func(t *testing.T) {
		if _, err := normalizeLocation(dtos.LocationBody{Name: strings.Repeat("a", 251)}); err == nil {
			t.Fatal("expected error for long name")
		}
		if _, err := normalizeLocation(dtos.LocationBody{Name: "Masjid", Address: strings.Repeat("a", 501)}); err == nil {
			t.Fatal("expected error for long address")
		}
		if _, err := normalizeLocation(dtos.LocationBody{Name: "Masjid", DefaultGate: strings.Repeat("a", 151)}); err == nil {
			t.Fatal("expected error for long default gate")
		}
	})
}
