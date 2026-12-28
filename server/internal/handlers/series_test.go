package handlers

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/models"
)

func TestNormalizeEventSeriesDefaults(t *testing.T) {
	s, err := normalizeEventSeries(dtos.EventSeriesBody{
		Title:              "Kajian Fiqih Muamalah",
		CertificateEnabled: true,
	}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Slug != "kajian-fiqih-muamalah" {
		t.Errorf("slug = %q, want kajian-fiqih-muamalah", s.Slug)
	}
	if s.CertificateThresholdPercent != models.DefaultCertificateThresholdPercent {
		t.Errorf("threshold = %d, want %d", s.CertificateThresholdPercent, models.DefaultCertificateThresholdPercent)
	}
	if s.Syllabus != "" || s.IsPublic {
		t.Errorf("expected empty syllabus and private default, got syllabus=%q is_public=%v", s.Syllabus, s.IsPublic)
	}
}

func TestNormalizeEventSeriesPreservesOmittedFields(t *testing.T) {
	existing := &models.EventSeries{
		Syllabus: "Silabus lama",
		IsPublic: true,
	}
	got, err := normalizeEventSeries(dtos.EventSeriesBody{
		Title:              "Kajian Fiqih",
		CertificateEnabled: true,
	}, existing)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Syllabus != "Silabus lama" || !got.IsPublic {
		t.Fatalf("expected existing syllabus/is_public preserved, got syllabus=%q is_public=%v", got.Syllabus, got.IsPublic)
	}

	newSyllabus := "Silabus baru"
	newPublic := false
	updated, err := normalizeEventSeries(dtos.EventSeriesBody{
		Title:              "Kajian Fiqih",
		Syllabus:           &newSyllabus,
		IsPublic:           &newPublic,
		CertificateEnabled: true,
	}, existing)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Syllabus != "Silabus baru" || updated.IsPublic {
		t.Fatalf("expected updated syllabus/is_public, got syllabus=%q is_public=%v", updated.Syllabus, updated.IsPublic)
	}
}

func TestNormalizeEventSeriesValidation(t *testing.T) {
	if _, err := normalizeEventSeries(dtos.EventSeriesBody{Title: "   "}, nil); err == nil {
		t.Error("expected error for empty title")
	}
	if _, err := normalizeEventSeries(dtos.EventSeriesBody{
		Title:                       "Seri",
		CertificateThresholdPercent: 101,
	}, nil); err == nil {
		t.Error("expected error for threshold > 100")
	}
	tooLong := strings.Repeat("s", models.MaxSeriesSyllabusLen+1)
	if _, err := normalizeEventSeries(dtos.EventSeriesBody{
		Title:    "Seri",
		Syllabus: &tooLong,
	}, nil); err == nil {
		t.Error("expected error for syllabus exceeding max length")
	}
}

func TestValidateLinkSeriesEventsBody(t *testing.T) {
	if err := validateLinkSeriesEventsBody(dtos.LinkSeriesEventsBody{EventIDs: nil}); err == nil {
		t.Error("expected error when event_ids is nil")
	}
	if err := validateLinkSeriesEventsBody(dtos.LinkSeriesEventsBody{EventIDs: []uuid.UUID{}}); err != nil {
		t.Errorf("unexpected error for empty event_ids slice: %v", err)
	}
	if err := validateLinkSeriesEventsBody(dtos.LinkSeriesEventsBody{EventIDs: []uuid.UUID{uuid.New()}}); err != nil {
		t.Errorf("unexpected error for non-empty event_ids slice: %v", err)
	}
}
