package ticketpdf

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"

	"eventin/internal/lib/constant"
	"eventin/internal/lib/rupiah"
)

const (
	pageWidth  = 595.28 // A4 width in pt
	pageHeight = 841.89 // A4 height in pt
	cardLeft   = 48.0
	cardRight  = 547.28
	cardWidth  = cardRight - cardLeft
	cardTop    = 788.0
	cardBottom = 72.0
)

// ErrNoTickets is returned when rendering is requested with zero tickets.
var ErrNoTickets = errors.New("tidak ada tiket untuk dibuat")

// TicketData holds every field rendered onto a branded ticket PDF page.
type TicketData struct {
	OrganizerAppName string
	OrganizerName    string
	OrganizerContact string
	ThemeColor       string

	EventTitle   string
	EventSlug    string
	Speaker      string
	StartsAt     time.Time
	HijriDate    string
	EndTimeLabel string
	Price        int
	Timezone     string
	Location     string

	AttendeeName string
	SessionTitle string
	Area         string
	Gate         string
	Code         string
	Token        string
}

// RenderSingle returns a single-page branded PDF document for one ticket.
func RenderSingle(ticket TicketData) ([]byte, error) {
	return RenderBulk([]TicketData{ticket})
}

// RenderBulk returns a multi-page branded PDF document with one ticket per page.
func RenderBulk(tickets []TicketData) ([]byte, error) {
	if len(tickets) == 0 {
		return nil, ErrNoTickets
	}
	streams := make([][]byte, 0, len(tickets))
	for i, ticket := range tickets {
		if strings.TrimSpace(ticket.Token) == "" {
			return nil, fmt.Errorf("tiket #%d tidak memiliki token QR", i+1)
		}
		stream, err := buildTicketPageStream(ticket)
		if err != nil {
			return nil, fmt.Errorf("gagal membuat halaman tiket #%d: %w", i+1, err)
		}
		streams = append(streams, stream)
	}
	return assemblePDF(streams), nil
}

func buildTicketPageStream(t TicketData) ([]byte, error) {
	qr, err := qrcode.New(t.Token, qrcode.Medium)
	if err != nil {
		return nil, err
	}
	qr.DisableBorder = false

	accent := ParseHexColor(t.ThemeColor)
	orgName := firstNonEmpty(t.OrganizerName, t.OrganizerAppName, constant.UnnamedOrganizer)
	orgBrand := firstNonEmpty(t.OrganizerAppName, orgName)

	var buf bytes.Buffer
	// Subtle outer card border with white background.
	fmt.Fprintf(&buf, "1 1 1 rg %.2f %.2f %.2f %.2f re f\n", cardLeft, cardBottom, cardWidth, cardTop-cardBottom)
	fmt.Fprintf(&buf, "0.84 0.89 0.87 RG 1 w %.2f %.2f %.2f %.2f re S\n", cardLeft, cardBottom, cardWidth, cardTop-cardBottom)

	// Organizer-branded header banner.
	headerHeight := 88.0
	headerBottom := cardTop - headerHeight
	fmt.Fprintf(&buf, "%.3f %.3f %.3f rg %.2f %.2f %.2f %.2f re f\n", accent.R, accent.G, accent.B, cardLeft, headerBottom, cardWidth, headerHeight)

	writeText(&buf, "F2", 11, 1, 1, 1, cardLeft+24, cardTop-32, strings.ToUpper(orgBrand))
	writeText(&buf, "F1", 10, 0.90, 0.97, 0.95, cardLeft+24, cardTop-50, orgName)
	writeText(&buf, "F2", 11, 1, 1, 1, cardRight-118, cardTop-34, "TIKET MASUK")

	// Event title block.
	y := headerBottom - 36
	titleLines := wrapText(firstNonEmpty(t.EventTitle, "Acara"), 44)
	if len(titleLines) > 3 {
		titleLines = titleLines[:3]
	}
	for _, line := range titleLines {
		writeText(&buf, "F2", 19, 0.08, 0.22, 0.20, cardLeft+24, y, line)
		y -= 24
	}
	if speaker := strings.TrimSpace(t.Speaker); speaker != "" {
		writeText(&buf, "F1", 11, 0.32, 0.42, 0.40, cardLeft+24, y-2, "Pemateri: "+speaker)
		y -= 18
	}

	// Horizontal divider.
	y -= 10
	fmt.Fprintf(&buf, "0.84 0.89 0.87 RG 0.8 w %.2f %.2f m %.2f %.2f l S\n", cardLeft+24, y, cardRight-24, y)
	y -= 26

	// Event & ticket metadata rows.
	y = drawField(&buf, cardLeft+24, y, "WAKTU & ZONA WAKTU", formatEventTime(t), 58)
	y = drawField(&buf, cardLeft+24, y, "LOKASI", t.Location, 58)

	// Two-column layout for attendee & session/area/gate.
	// The price shares the name's row: a row of its own would shrink the QR.
	drawSingleField(&buf, cardLeft+24+(cardWidth-48)*2/3, y, "HTM", rupiah.Format(t.Price))
	y = drawField(&buf, cardLeft+24, y, "NAMA PESERTA", firstNonEmpty(t.AttendeeName, "-"), 44)
	metaItems := buildTicketMetaPairs(t)
	if len(metaItems) > 0 {
		colWidth := (cardWidth - 48) / float64(len(metaItems))
		if len(metaItems) > 3 {
			colWidth = (cardWidth - 48) / 3
		}
		for i, item := range metaItems {
			col := i % 3
			if i > 0 && col == 0 {
				y -= 42
			}
			drawSingleField(&buf, cardLeft+24+float64(col)*colWidth, y, item.label, item.value)
		}
		y -= 46
	}

	// Dashed tear line before QR section.
	qrDividerY := cardBottom + 318
	if y < qrDividerY+18 {
		qrDividerY = y - 14
	}
	fmt.Fprintf(&buf, "0.72 0.79 0.76 RG 1 w [4 4] 0 d %.2f %.2f m %.2f %.2f l S [] 0 d\n", cardLeft+16, qrDividerY, cardRight-16, qrDividerY)

	// Centered vector QR code (crisp at any zoom/print DPI).
	// Long event details push the divider down; the QR shrinks by the same
	// amount so the manual code never runs into the footer.
	qrSize := 196.0 - (cardBottom + 318 - qrDividerY)
	qrX := (pageWidth - qrSize) / 2
	qrY := qrDividerY - 22 - qrSize
	drawVectorQR(&buf, qr.Bitmap(), qrX, qrY, qrSize)

	// Manual code below QR.
	codeLabelY := qrY - 26
	writeCenteredText(&buf, "F1", 9, 0.36, 0.46, 0.44, pageWidth/2, codeLabelY, "KODE MANUAL CHECK-IN")
	codeText := strings.TrimSpace(t.Code)
	if codeText == "" {
		codeText = "-"
	}
	writeCenteredText(&buf, "F3", 20, 0.08, 0.22, 0.20, pageWidth/2, codeLabelY-24, codeText)

	// Footer instructions and organizer contact.
	footerY := cardBottom + 24
	writeCenteredText(&buf, "F1", 9, 0.32, 0.42, 0.40, pageWidth/2, footerY+14, "Tunjukkan QR code atau kode manual ini kepada petugas saat check-in.")
	if contact := strings.TrimSpace(t.OrganizerContact); contact != "" {
		writeCenteredText(&buf, "F1", 8.5, 0.45, 0.54, 0.52, pageWidth/2, footerY, orgName+" - "+contact)
	} else {
		writeCenteredText(&buf, "F1", 8.5, 0.45, 0.54, 0.52, pageWidth/2, footerY, orgName)
	}

	return buf.Bytes(), nil
}

type metaPair struct {
	label string
	value string
}

func buildTicketMetaPairs(t TicketData) []metaPair {
	var items []metaPair
	if s := strings.TrimSpace(t.SessionTitle); s != "" {
		items = append(items, metaPair{label: "SESI", value: s})
	}
	if a := FormatArea(t.Area); a != "" {
		items = append(items, metaPair{label: "AREA", value: a})
	}
	if g := strings.TrimSpace(t.Gate); g != "" {
		items = append(items, metaPair{label: "GERBANG", value: g})
	}
	return items
}

func drawField(buf *bytes.Buffer, x, y float64, label, value string, maxChars int) float64 {
	writeText(buf, "F1", 8, 0.42, 0.52, 0.50, x, y, label)
	y -= 15
	lines := wrapText(firstNonEmpty(value, "-"), maxChars)
	if len(lines) > 2 {
		lines = lines[:2]
	}
	for _, line := range lines {
		writeText(buf, "F2", 12, 0.08, 0.22, 0.20, x, y, line)
		y -= 15
	}
	return y - 10
}

func drawSingleField(buf *bytes.Buffer, x, y float64, label, value string) {
	writeText(buf, "F1", 8, 0.42, 0.52, 0.50, x, y, label)
	lines := wrapText(firstNonEmpty(value, "-"), 22)
	text := "-"
	if len(lines) > 0 {
		text = lines[0]
	}
	writeText(buf, "F2", 11, 0.08, 0.22, 0.20, x, y-15, text)
}

func drawVectorQR(buf *bytes.Buffer, bitmap [][]bool, x, y, size float64) {
	n := len(bitmap)
	if n == 0 {
		return
	}
	module := size / float64(n)
	// Solid white backdrop guarantees clean quiet zone contrast.
	fmt.Fprintf(buf, "1 1 1 rg %.2f %.2f %.2f %.2f re f\n", x, y, size, size)
	buf.WriteString("0 0 0 rg\n")
	for row := 0; row < n; row++ {
		rectY := y + float64(n-1-row)*module
		col := 0
		for col < n {
			if !bitmap[row][col] {
				col++
				continue
			}
			// Merge horizontal runs into a single rectangle to keep PDFs compact.
			start := col
			for col < n && bitmap[row][col] {
				col++
			}
			rectX := x + float64(start)*module
			rectW := float64(col-start) * module
			fmt.Fprintf(buf, "%.2f %.2f %.2f %.2f re f\n", rectX, rectY, rectW, module)
		}
	}
}

func writeText(buf *bytes.Buffer, font string, size, r, g, b, x, y float64, text string) {
	fmt.Fprintf(buf, "%.3f %.3f %.3f rg BT %.2f %.2f Td", r, g, b, x, y)
	for _, run := range splitRuns(sanitizeText(text)) {
		if run.arabic {
			fmt.Fprintf(buf, " /%s %.1f Tf <%s> Tj", arabicFont, size, arabicHex(visualArabic(run.text)))
			continue
		}
		fmt.Fprintf(buf, " /%s %.1f Tf (%s) Tj", font, size, escapePDF(run.text))
	}
	buf.WriteString(" ET\n")
}

func writeCenteredText(buf *bytes.Buffer, font string, size, r, g, b, centerX, y float64, text string) {
	clean := sanitizeText(text)
	estWidth := estimateTextWidth(font, clean, size)
	x := centerX - estWidth/2
	if x < cardLeft+16 {
		x = cardLeft + 16
	}
	writeText(buf, font, size, r, g, b, x, y, clean)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// assemblePDF writes a valid PDF 1.4 file with exact byte-offset xref table.
func assemblePDF(pageStreams [][]byte) []byte {
	return assemblePDFWithSize(pageStreams, pageWidth, pageHeight)
}

func assemblePDFWithSize(pageStreams [][]byte, width, height float64) []byte {
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")

	offsets := make([]int, 1) // index 0 reserved for free object 0
	writeObj := func(id int, body string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", id, body)
	}

	// Fixed objects: 1=Catalog, 2=Pages, 3=Helvetica, 4=Helvetica-Bold, 5=Courier-Bold
	pageCount := len(pageStreams)
	kids := make([]string, 0, pageCount)
	for i := 0; i < pageCount; i++ {
		pageObjID := 6 + i*2
		kids = append(kids, fmt.Sprintf("%d 0 R", pageObjID))
	}

	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	writeObj(2, fmt.Sprintf("<< /Type /Pages /Kids [ %s ] /Count %d >>", strings.Join(kids, " "), pageCount))
	writeObj(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	writeObj(4, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	writeObj(5, "<< /Type /Font /Subtype /Type1 /BaseFont /Courier-Bold /Encoding /WinAnsiEncoding >>")

	fonts := "/F1 3 0 R /F2 4 0 R /F3 5 0 R"
	arabicFontID := 6 + pageCount*2
	usesArabic := slices.ContainsFunc(pageStreams, func(stream []byte) bool {
		return bytes.Contains(stream, []byte("/"+arabicFont+" "))
	})
	if usesArabic {
		fonts += fmt.Sprintf(" /%s %d 0 R", arabicFont, arabicFontID)
	}

	for i, stream := range pageStreams {
		pageObjID := 6 + i*2
		contentObjID := pageObjID + 1
		writeObj(pageObjID, fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << %s >> >> /Contents %d 0 R >>",
			width, height, fonts, contentObjID,
		))
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n<< /Length %d >>\nstream\n", contentObjID, len(stream))
		out.Write(stream)
		out.WriteString("endstream\nendobj\n")
	}

	if usesArabic {
		for i, body := range arabicFontObjects(arabicFontID) {
			writeObj(arabicFontID+i, body)
		}
	}

	xrefOffset := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n", len(offsets))
	out.WriteString("0000000000 65535 f \n")
	for i := 1; i < len(offsets); i++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xrefOffset)
	return out.Bytes()
}
