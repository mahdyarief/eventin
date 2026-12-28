package models

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNormalizeEmail(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"  Budi@Example.COM ", "budi@example.com"},
		{"siti@masjid.id", "siti@masjid.id"},
		{"   ", ""},
	}
	for _, tc := range cases {
		if got := NormalizeEmail(tc.input); got != tc.want {
			t.Errorf("NormalizeEmail(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestComputeAttendancePercent(t *testing.T) {
	cases := []struct {
		attended int
		total    int
		want     int
	}{
		{0, 0, 0},
		{0, 4, 0},
		{1, 4, 25},
		{2, 4, 50},
		{3, 4, 75},
		{4, 4, 100},
		{5, 4, 100},
		{2, 3, 67},
	}
	for _, tc := range cases {
		if got := ComputeAttendancePercent(tc.attended, tc.total); got != tc.want {
			t.Errorf("ComputeAttendancePercent(%d, %d) = %d, want %d", tc.attended, tc.total, got, tc.want)
		}
	}
}

func TestIsEligibleForCertificate(t *testing.T) {
	cases := []struct {
		name      string
		attended  int
		total     int
		threshold int
		want      bool
	}{
		{"4 pertemuan ambang 75% hadir 3x lulus", 3, 4, 75, true},
		{"4 pertemuan ambang 75% hadir 2x belum", 2, 4, 75, false},
		{"4 pertemuan ambang 75% hadir 4x lulus", 4, 4, 75, true},
		{"4 pertemuan ambang 75% hadir 0x belum", 0, 4, 75, false},
		{"0 pertemuan belum", 0, 0, 75, false},
		{"3 pertemuan ambang 67% hadir 2x belum (exact integer check)", 2, 3, 67, false},
		{"3 pertemuan ambang 66% hadir 2x lulus", 2, 3, 66, true},
		{"ambang 100% hadir 3/4 belum", 3, 4, 100, false},
		{"ambang 100% hadir 4/4 lulus", 4, 4, 100, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsEligibleForCertificate(tc.attended, tc.total, tc.threshold); got != tc.want {
				t.Errorf("IsEligibleForCertificate(%d, %d, %d) = %v, want %v",
					tc.attended, tc.total, tc.threshold, got, tc.want)
			}
		})
	}
}

func TestFormatCertificateNumber(t *testing.T) {
	id := uuid.MustParse("01937f5a-1234-7000-8000-abcdef123456")
	issued := time.Date(2026, 5, 10, 8, 0, 0, 0, time.UTC)
	got := FormatCertificateNumber("kajian-tafsir-juz-amma", issued, id)
	if !strings.HasPrefix(got, "SRT-KAJIANTA-2026-") {
		t.Fatalf("unexpected certificate prefix: %s", got)
	}
	if !strings.HasSuffix(got, "EF123456") {
		t.Fatalf("unexpected certificate suffix: %s", got)
	}
}

func TestRequiredSessionsForCertificate(t *testing.T) {
	cases := []struct {
		total     int
		threshold int
		want      int
	}{
		{0, 75, 0},
		{4, 0, 0},
		{4, 75, 3},
		{3, 67, 3},
		{3, 66, 2},
		{4, 100, 4},
		{1, 1, 1},
		{5, 75, 4},
	}
	for _, tc := range cases {
		if got := RequiredSessionsForCertificate(tc.total, tc.threshold); got != tc.want {
			t.Errorf("RequiredSessionsForCertificate(%d, %d) = %d, want %d", tc.total, tc.threshold, got, tc.want)
		}
	}
}

func TestIsCountedSeriesEventStatus(t *testing.T) {
	cases := []struct {
		status string
		want   bool
	}{
		{EventStatusDraft, false},
		{EventStatusCancelled, false},
		{EventStatusPublished, true},
		{EventStatusClosed, true},
		{EventStatusArchived, true},
	}
	for _, tc := range cases {
		if got := IsCountedSeriesEventStatus(tc.status); got != tc.want {
			t.Errorf("IsCountedSeriesEventStatus(%q) = %v, want %v", tc.status, got, tc.want)
		}
	}
}

func TestEventSeriesMarshalEmptyEvents(t *testing.T) {
	series := EventSeries{
		Title:  "Seri Kosong",
		Events: []EventSeriesItem{},
	}
	raw, err := json.Marshal(series)
	if err != nil {
		t.Fatalf("unexpected marshal error: %v", err)
	}
	if !strings.Contains(string(raw), `"events":[]`) {
		t.Fatalf("expected JSON to contain \"events\":[], got %s", string(raw))
	}
}
