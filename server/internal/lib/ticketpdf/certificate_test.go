package ticketpdf

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

func TestRenderCertificate(t *testing.T) {
	pdf, err := RenderCertificate(CertificateData{
		OrganizerAppName:  "Eventin",
		OrganizerName:     "Masjid Al-Ikhlas",
		OrganizerContact:  "info@masjid.id",
		ThemeColor:        "#0f766e",
		SeriesTitle:       "Kajian Tafsir Juz Amma",
		AttendeeName:      "Ahmad Fauzi",
		AttendeeEmail:     "ahmad@example.com",
		AttendedCount:     3,
		TotalSessions:     4,
		AttendancePercent: 75,
		ThresholdPercent:  75,
		CertificateNumber: "SRT-KAJIANTA-2026-EF123456",
		IssuedAt:          time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC),
		SignerName:        "Ust. Abdullah",
		SignerTitle:       "Ketua Panitia",
	})
	if err != nil {
		t.Fatalf("RenderCertificate returned error: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4\n")) {
		t.Fatalf("expected PDF-1.4 header")
	}
	for _, want := range []string{
		"MediaBox [0 0 841.89 595.28]",
		"SERTIFIKAT KEHADIRAN",
		"Ahmad Fauzi",
		"Kajian Tafsir Juz Amma",
		"SRT-KAJIANTA-2026-EF123456",
		"3 dari 4 pertemuan \\(75%\\)",
		"Ust. Abdullah",
		"%%EOF",
	} {
		if !bytes.Contains(pdf, []byte(want)) {
			t.Errorf("expected certificate PDF to contain %q", want)
		}
	}
}

func TestRenderCertificateMissingFields(t *testing.T) {
	_, err := RenderCertificate(CertificateData{SeriesTitle: "Seri"})
	if !errors.Is(err, ErrInvalidCertificate) {
		t.Fatalf("expected ErrInvalidCertificate, got %v", err)
	}
}
