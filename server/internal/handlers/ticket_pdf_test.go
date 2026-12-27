package handlers

import (
	"testing"
	"time"

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/emailtpl"
	"eventin/internal/repositories"
)

func TestToTicketPDFDataMapsAllFields(t *testing.T) {
	org := emailtpl.TemplateData{
		OrganizerAppName: "Eventin",
		OrganizerName:    "DKM Nurul Iman",
		OrganizerContact: "info@nuruliman.id",
	}
	start := time.Date(2026, 12, 27, 2, 0, 0, 0, time.UTC)
	item := repositories.ExportableTicket{
		AttendeeName: "Siti Aminah",
		SessionTitle: "Sesi Akhwat",
		Area:         "akhwat",
		Gate:         "Pintu B",
		Token:        "tok_123",
		Code:         "XYZ987654321",
		EventTitle:   "Kajian Muslimah",
		EventSlug:    "kajian-muslimah",
		Speaker:      "Ustadzah Aisyah",
		StartsAt:     start,
		Timezone:     "Asia/Jakarta",
		Location:     "Aula Utama",
		ThemeColor:   "#0f766e",
	}
	got := toTicketPDFData(org, item)
	if got.OrganizerName != org.OrganizerName || got.EventTitle != item.EventTitle || got.Code != item.Code || got.Gate != item.Gate {
		t.Fatalf("unexpected mapped ticket PDF data: %+v", got)
	}
}

func TestNoExportableTicketsErr(t *testing.T) {
	statusNone, _ := apperr.From(noExportableTicketsErr(0))
	if statusNone != int(apperr.KindNotFound) {
		t.Fatalf("expected status %d for 0 skipped, got %d", apperr.KindNotFound, statusNone)
	}
	statusLegacy, _ := apperr.From(noExportableTicketsErr(3))
	if statusLegacy != int(apperr.KindConflict) {
		t.Fatalf("expected status %d for legacy skipped tickets, got %d", apperr.KindConflict, statusLegacy)
	}
}
