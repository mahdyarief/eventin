package handlers

import (
	"testing"
	"time"

	"eventin/internal/models"
)

func baseValidEvent() models.Event {
	now := time.Now().UTC().Truncate(time.Minute)
	return models.Event{
		Title:                "Kajian Ahad",
		Slug:                 "kajian-ahad",
		Location:             "Masjid Al-Ikhlas",
		Timezone:             "Asia/Jakarta",
		StartsAt:             now.Add(24 * time.Hour),
		RegistrationOpensAt:  now,
		RegistrationClosesAt: now.Add(12 * time.Hour),
		Capacity:             100,
		Status:               models.EventStatusDraft,
	}
}

func TestValidateEventCustomization(t *testing.T) {
	e := baseValidEvent()
	e.ThemeColor = " #0F5F73 "
	e.CTAText = "  Daftar Kajian  "
	e.ExtraLinks = []models.EventLink{
		{Label: "  Panduan Parkir ", URL: " https://example.com/parkir "},
	}
	e.TicketHolderInfo = "  Link Zoom: https://example.com/zoom  "

	if err := validateEvent(&e); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if e.ThemeColor != "#0f5f73" {
		t.Fatalf("theme color = %q, want #0f5f73", e.ThemeColor)
	}
	if e.CTAText != "Daftar Kajian" {
		t.Fatalf("cta text = %q, want Daftar Kajian", e.CTAText)
	}
	if len(e.ExtraLinks) != 1 || e.ExtraLinks[0].Label != "Panduan Parkir" || e.ExtraLinks[0].URL != "https://example.com/parkir" {
		t.Fatalf("unexpected extra links: %+v", e.ExtraLinks)
	}
	if e.TicketHolderInfo != "Link Zoom: https://example.com/zoom" {
		t.Fatalf("ticket holder info = %q", e.TicketHolderInfo)
	}
}

func TestValidateEventCustomizationRejectsInvalid(t *testing.T) {
	t.Run("invalid theme color", func(t *testing.T) {
		e := baseValidEvent()
		e.ThemeColor = "red"
		if err := validateEvent(&e); err == nil {
			t.Fatal("expected error for invalid theme color")
		}
	})
	t.Run("non-https extra link", func(t *testing.T) {
		e := baseValidEvent()
		e.ExtraLinks = []models.EventLink{{Label: "Info", URL: "http://example.com"}}
		if err := validateEvent(&e); err == nil {
			t.Fatal("expected error for non-https URL")
		}
	})
	t.Run("too many links", func(t *testing.T) {
		e := baseValidEvent()
		for i := 0; i < 11; i++ {
			e.ExtraLinks = append(e.ExtraLinks, models.EventLink{Label: "Info", URL: "https://example.com"})
		}
		if err := validateEvent(&e); err == nil {
			t.Fatal("expected error for too many links")
		}
	})
}

func TestStripPublicEventSecrets(t *testing.T) {
	e := models.Event{
		Title:            "Kajian",
		TicketHolderInfo: "Rahasia pemegang tiket",
	}
	stripPublicEventSecrets(&e)
	if e.TicketHolderInfo != "" {
		t.Fatalf("expected ticket holder info cleared, got %q", e.TicketHolderInfo)
	}
	if e.ExtraLinks == nil {
		t.Fatal("expected non-nil empty extra_links slice")
	}
}

func TestCloneEventBaseCopiesCustomization(t *testing.T) {
	source := baseValidEvent()
	source.ThemeColor = "#3730a3"
	source.CTAText = "Ambil Tiket"
	source.ExtraLinks = []models.EventLink{{Label: "Modul", URL: "https://example.com/modul"}}
	source.TicketHolderInfo = "Masuk lewat pintu timur."

	cloned := cloneEventBase(source)
	if cloned.ThemeColor != source.ThemeColor || cloned.CTAText != source.CTAText || cloned.TicketHolderInfo != source.TicketHolderInfo {
		t.Fatalf("customization not copied: %+v", cloned)
	}
	if len(cloned.ExtraLinks) != 1 || cloned.ExtraLinks[0] != source.ExtraLinks[0] {
		t.Fatalf("extra links not copied: %+v", cloned.ExtraLinks)
	}
	source.ThemeColor = "#f5c542"
	if got := cloneEventBase(source).ThemeColor; got != "" {
		t.Fatalf("unreadable theme color copied: %q", got)
	}
	cloned.ExtraLinks[0].Label = "Changed"
	if source.ExtraLinks[0].Label != "Modul" {
		t.Fatal("mutating cloned links mutated source links")
	}
}
