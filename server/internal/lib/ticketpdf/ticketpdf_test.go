package ticketpdf

import (
	"archive/zip"
	"bytes"
	"strconv"
	"strings"
	"testing"
	"time"
)

func sampleTicket(name, code, token string) TicketData {
	return TicketData{
		OrganizerAppName: "Eventin Masjid",
		OrganizerName:    "DKM Al-Ikhlas",
		OrganizerContact: "admin@alikhlas.id",
		ThemeColor:       "#0f766e",
		EventTitle:       "Kajian Rutin Akhir Pekan (Seri 1)",
		EventSlug:        "kajian-rutin",
		Speaker:          "Ust. Ahmad Fauzan",
		StartsAt:         time.Date(2026, 12, 27, 1, 0, 0, 0, time.UTC),
		Timezone:         "Asia/Jakarta",
		HijriDate:        "18 Rajab 1448 H",
		Price:            50_000,
		Location:         "Masjid Agung Al-Ikhlas, Bandung",
		AttendeeName:     name,
		SessionTitle:     "Sesi Pagi",
		Area:             "ikhwan",
		Gate:             "Gerbang Utara",
		Code:             code,
		Token:            token,
	}
}

func TestRenderSingleProducesValidPDF(t *testing.T) {
	data, err := RenderSingle(sampleTicket("Budi Santoso", "ABCD1234EFGH", "tok_sample_single_123456"))
	if err != nil {
		t.Fatalf("RenderSingle failed: %v", err)
	}
	assertValidPDF(t, data, 1)

	content := string(data)
	for _, want := range []string{
		"DKM Al-Ikhlas",
		"EVENTIN MASJID",
		`Kajian Rutin Akhir Pekan \(Seri 1\)`,
		"Ahad, 27 Desember 2026 / 18 Rajab 1448 H - 08.00 WIB",
		"Asia/Jakarta",
		"Masjid Agung Al-Ikhlas, Bandung",
		"Budi Santoso",
		"Sesi Pagi",
		"Ikhwan",
		"Gerbang Utara",
		"Rp50.000",
		"ABCD1234EFGH",
		"admin@alikhlas.id",
		"re f",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("PDF missing expected content %q", want)
		}
	}
}

func TestRenderBulkProducesMultiPagePDF(t *testing.T) {
	tickets := []TicketData{
		sampleTicket("Ahmad Satu", "CODE00000001", "tok_bulk_1"),
		sampleTicket("Fatimah Dua", "CODE00000002", "tok_bulk_2"),
		sampleTicket("Umar Tiga", "CODE00000003", "tok_bulk_3"),
	}
	data, err := RenderBulk(tickets)
	if err != nil {
		t.Fatalf("RenderBulk failed: %v", err)
	}
	assertValidPDF(t, data, 3)

	content := string(data)
	for _, code := range []string{"CODE00000001", "CODE00000002", "CODE00000003"} {
		if !strings.Contains(content, code) {
			t.Errorf("bulk PDF missing code %q", code)
		}
	}
}

func TestRenderBulkEmptyReturnsErrNoTickets(t *testing.T) {
	if _, err := RenderBulk(nil); err != ErrNoTickets {
		t.Fatalf("expected ErrNoTickets, got %v", err)
	}
}

func TestRenderQRZipProducesValidArchive(t *testing.T) {
	tickets := []TicketData{
		sampleTicket("Ahmad Satu", "CODE00000001", "tok_zip_1"),
		sampleTicket("Fatimah Az-Zahra", "CODE00000002", "tok_zip_2"),
	}
	raw, err := RenderQRZip(tickets)
	if err != nil {
		t.Fatalf("RenderQRZip failed: %v", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("invalid ZIP archive: %v", err)
	}
	if len(zr.File) != 2 {
		t.Fatalf("expected 2 files in ZIP, got %d", len(zr.File))
	}

	pngSig := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	for _, f := range zr.File {
		if !strings.HasSuffix(f.Name, ".png") {
			t.Errorf("expected PNG entry, got %q", f.Name)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open %q failed: %v", f.Name, err)
		}
		buf := make([]byte, len(pngSig))
		n, err := rc.Read(buf)
		_ = rc.Close()
		if err != nil || n != len(pngSig) || !bytes.Equal(buf, pngSig) {
			t.Errorf("entry %q does not start with valid PNG signature", f.Name)
		}
	}
}

func TestRenderQRZipEmptyReturnsErrNoTickets(t *testing.T) {
	if _, err := RenderQRZip(nil); err != ErrNoTickets {
		t.Fatalf("expected ErrNoTickets, got %v", err)
	}
}

func assertValidPDF(t *testing.T, data []byte, wantPages int) {
	t.Helper()
	if !bytes.HasPrefix(data, []byte("%PDF-1.4\n")) {
		t.Fatalf("PDF missing %%PDF-1.4 header")
	}
	if !bytes.HasSuffix(data, []byte("%%EOF\n")) {
		t.Fatalf("PDF missing %%%%EOF trailer")
	}
	text := string(data)
	wantCount := "/Count " + strconv.Itoa(wantPages)
	if !strings.Contains(text, wantCount) {
		t.Fatalf("PDF missing %q", wantCount)
	}

	// Verify startxref points to the exact xref keyword offset.
	idx := strings.LastIndex(text, "startxref\n")
	if idx < 0 {
		t.Fatalf("PDF missing startxref")
	}
	rest := text[idx+len("startxref\n"):]
	nl := strings.IndexByte(rest, '\n')
	if nl < 0 {
		t.Fatalf("malformed startxref")
	}
	xrefOffset, err := strconv.Atoi(strings.TrimSpace(rest[:nl]))
	if err != nil {
		t.Fatalf("invalid xref offset: %v", err)
	}
	if xrefOffset <= 0 || xrefOffset+5 > len(data) || string(data[xrefOffset:xrefOffset+5]) != "xref\n" {
		t.Fatalf("xref offset %d does not point to xref table", xrefOffset)
	}
}
