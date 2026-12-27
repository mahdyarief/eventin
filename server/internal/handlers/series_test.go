package handlers

import (
	"testing"

	"eventin/internal/dtos"
	"eventin/internal/models"
)

func TestNormalizeEventSeriesDefaults(t *testing.T) {
	s, err := normalizeEventSeries(dtos.EventSeriesBody{
		Title:              "Kajian Fiqih Muamalah",
		CertificateEnabled: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Slug != "kajian-fiqih-muamalah" {
		t.Errorf("slug = %q, want kajian-fiqih-muamalah", s.Slug)
	}
	if s.CertificateThresholdPercent != models.DefaultCertificateThresholdPercent {
		t.Errorf("threshold = %d, want %d", s.CertificateThresholdPercent, models.DefaultCertificateThresholdPercent)
	}
}

func TestNormalizeEventSeriesValidation(t *testing.T) {
	if _, err := normalizeEventSeries(dtos.EventSeriesBody{Title: "   "}); err == nil {
		t.Error("expected error for empty title")
	}
	if _, err := normalizeEventSeries(dtos.EventSeriesBody{
		Title:                       "Seri",
		CertificateThresholdPercent: 101,
	}); err == nil {
		t.Error("expected error for threshold > 100")
	}
}
