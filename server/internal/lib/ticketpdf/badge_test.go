package ticketpdf

import (
	"strings"
	"testing"
)

func TestRenderBadgeSingleProducesValidPDFWithQR(t *testing.T) {
	data, err := RenderBadgeSingle(sampleTicket("Budi Santoso", "ABCD1234EFGH", "tok_badge_single_1"))
	if err != nil {
		t.Fatalf("RenderBadgeSingle failed: %v", err)
	}
	assertValidPDF(t, data, 1)

	content := string(data)
	for _, want := range []string{
		"TANDA NAMA",
		"DKM Al-Ikhlas",
		"EVENTIN MASJID",
		"Budi Santoso",
		"Sesi: Sesi Pagi",
		"Ikhwan - Gerbang: Gerbang Utara",
		"ABCD1234EFGH",
		"admin@alikhlas.id",
		"[4 3] 0 d", // dashed cut border
		"re f",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("badge PDF missing expected content %q", want)
		}
	}
}

func TestRenderBadgeSingleWithoutTokenOmitsQRGracefully(t *testing.T) {
	ticket := sampleTicket("Siti Rahma", "LEGACY999000", "")
	data, err := RenderBadgeSingle(ticket)
	if err != nil {
		t.Fatalf("RenderBadgeSingle without token failed: %v", err)
	}
	assertValidPDF(t, data, 1)

	content := string(data)
	if !strings.Contains(content, "LEGACY999000") {
		t.Errorf("expected manual code on legacy badge")
	}
	if !strings.Contains(content, "KODE MANUAL CHECK-IN") {
		t.Errorf("expected legacy manual code label")
	}
}

func TestRenderBadgeBulkPaginatesFourPerPage(t *testing.T) {
	tickets := []TicketData{
		sampleTicket("Peserta Satu", "BADGE0000001", "tok_b1"),
		sampleTicket("Peserta Dua", "BADGE0000002", "tok_b2"),
		sampleTicket("Peserta Tiga", "BADGE0000003", "tok_b3"),
		sampleTicket("Peserta Empat", "BADGE0000004", "tok_b4"),
		sampleTicket("Peserta Lima", "BADGE0000005", "tok_b5"),
	}
	data, err := RenderBadgeBulk(tickets)
	if err != nil {
		t.Fatalf("RenderBadgeBulk failed: %v", err)
	}
	assertValidPDF(t, data, 2)

	content := string(data)
	for _, code := range []string{"BADGE0000001", "BADGE0000002", "BADGE0000003", "BADGE0000004", "BADGE0000005"} {
		if !strings.Contains(content, code) {
			t.Errorf("bulk badge PDF missing code %q", code)
		}
	}
}

func TestRenderBadgeBulkEmptyReturnsErrNoTickets(t *testing.T) {
	if _, err := RenderBadgeBulk(nil); err != ErrNoTickets {
		t.Fatalf("expected ErrNoTickets, got %v", err)
	}
}

func TestBadgeNameStyleScalesByLength(t *testing.T) {
	shortSize, _ := badgeNameStyle("Ali")
	medSize, _ := badgeNameStyle("Muhammad Fajar Siddiq")
	longSize, _ := badgeNameStyle("Prof. Dr. Abdurrahman Al-Farabi Santoso")
	if !(shortSize > medSize && medSize > longSize) {
		t.Fatalf("expected font sizes to decrease with length: short=%.1f med=%.1f long=%.1f", shortSize, medSize, longSize)
	}
}
