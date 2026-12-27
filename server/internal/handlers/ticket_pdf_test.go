package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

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

func TestPathParamIDReadsNamedParam(t *testing.T) {
	eventID := uuid.New()
	regID := uuid.New()
	var gotID, gotRegID uuid.UUID

	app := fiber.New()
	app.Get("/events/:id/attendees/:registrationId/ticket.pdf", func(c fiber.Ctx) error {
		var err error
		gotID, err = pathID(c, "event")
		if err != nil {
			return err
		}
		gotRegID, err = pathParamID(c, "registrationId", "registration")
		if err != nil {
			return err
		}
		return c.SendStatus(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/events/"+eventID.String()+"/attendees/"+regID.String()+"/ticket.pdf", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if gotID != eventID {
		t.Fatalf("expected event id %s, got %s", eventID, gotID)
	}
	if gotRegID != regID {
		t.Fatalf("expected registration id %s, got %s", regID, gotRegID)
	}
}
