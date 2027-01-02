package ticketpdf

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"

	qrcode "github.com/skip2/go-qrcode"

	"eventin/internal/lib/constant"
	"eventin/internal/lib/eventdate"
)

const (
	badgeCols     = 2
	badgeRows     = 2
	badgesPerPage = badgeCols * badgeRows
	badgeWidth    = 252.0 // ~88.9 mm
	badgeHeight   = 368.0 // ~129.8 mm
	badgeGapX     = 28.0
	badgeGapY     = 28.0
	badgeMarginX  = (pageWidth - (badgeCols*badgeWidth + (badgeCols-1)*badgeGapX)) / 2
	badgeMarginY  = (pageHeight - (badgeRows*badgeHeight + (badgeRows-1)*badgeGapY)) / 2
	badgePadX     = 18.0
	badgeHeaderH  = 54.0
	badgeQRSize   = 96.0
)

// RenderBadgeSingle returns a single-page A4 PDF with one cut-ready name badge centered on the sheet.
func RenderBadgeSingle(ticket TicketData) ([]byte, error) {
	var buf bytes.Buffer
	x := (pageWidth - badgeWidth) / 2
	y := (pageHeight - badgeHeight) / 2
	if err := drawBadge(&buf, ticket, x, y); err != nil {
		return nil, fmt.Errorf("gagal membuat tanda nama: %w", err)
	}
	return assemblePDF([][]byte{buf.Bytes()}), nil
}

// RenderBadgeBulk returns an A4 PDF arranged as a 2x2 cut-ready grid (4 name badges per page).
// Tickets without a stored QR token are still rendered cleanly without the QR graphic.
func RenderBadgeBulk(tickets []TicketData) ([]byte, error) {
	if len(tickets) == 0 {
		return nil, ErrNoTickets
	}
	pageCount := (len(tickets) + badgesPerPage - 1) / badgesPerPage
	streams := make([][]byte, 0, pageCount)
	for start := 0; start < len(tickets); start += badgesPerPage {
		end := start + badgesPerPage
		if end > len(tickets) {
			end = len(tickets)
		}
		stream, err := buildBadgePageStream(tickets[start:end])
		if err != nil {
			return nil, fmt.Errorf("gagal membuat halaman tanda nama: %w", err)
		}
		streams = append(streams, stream)
	}
	return assemblePDF(streams), nil
}

func buildBadgePageStream(items []TicketData) ([]byte, error) {
	var buf bytes.Buffer
	for i, item := range items {
		col := i % badgeCols
		row := i / badgeCols
		x := badgeMarginX + float64(col)*(badgeWidth+badgeGapX)
		y := pageHeight - badgeMarginY - float64(row+1)*badgeHeight - float64(row)*badgeGapY
		if err := drawBadge(&buf, item, x, y); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

func drawBadge(buf *bytes.Buffer, t TicketData, x, y float64) error {
	accent := ParseHexColor(t.ThemeColor)
	orgName := firstNonEmpty(t.OrganizerName, t.OrganizerAppName, constant.UnnamedOrganizer)
	orgBrand := firstNonEmpty(t.OrganizerAppName, orgName)

	// Card background.
	fmt.Fprintf(buf, "1 1 1 rg %.2f %.2f %.2f %.2f re f\n", x, y, badgeWidth, badgeHeight)

	// Dashed cut border and subtle corner crop marks.
	drawCutGuides(buf, x, y, badgeWidth, badgeHeight)

	// Organizer-branded header band.
	headerBottom := y + badgeHeight - badgeHeaderH
	fmt.Fprintf(buf, "%.3f %.3f %.3f rg %.2f %.2f %.2f %.2f re f\n", accent.R, accent.G, accent.B, x, headerBottom, badgeWidth, badgeHeaderH)

	// Lanyard punch hole guide centered near top edge.
	holeW := 34.0
	holeH := 6.0
	holeX := x + (badgeWidth-holeW)/2
	holeY := y + badgeHeight - 13.0
	fmt.Fprintf(buf, "1 1 1 rg %.2f %.2f %.2f %.2f re f\n", holeX, holeY, holeW, holeH)

	writeText(buf, "F2", 9.0, 1, 1, 1, x+badgePadX, headerBottom+26, truncateText(strings.ToUpper(orgBrand), 20))
	writeText(buf, "F1", 7.5, 0.90, 0.97, 0.95, x+badgePadX, headerBottom+13, truncateText(orgName, 26))
	writeText(buf, "F2", 7.0, 1, 1, 1, x+badgeWidth-badgePadX-50, headerBottom+26, "TANDA NAMA")

	// Event title and compact schedule/location line.
	curY := headerBottom - 18
	titleLines := wrapText(firstNonEmpty(t.EventTitle, "Acara"), 28)
	if len(titleLines) > 2 {
		titleLines = titleLines[:2]
	}
	for _, line := range titleLines {
		writeCenteredInBox(buf, "F2", 10.5, 0.14, 0.24, 0.22, x, badgeWidth, curY, line)
		curY -= 13
	}
	for _, line := range wrapText(eventdate.Format(t.StartsAt, t.Timezone, t.HijriDate, ""), 44) {
		writeCenteredInBox(buf, "F1", 7.0, 0.42, 0.50, 0.48, x, badgeWidth, curY-1, line)
		curY -= 9
	}

	// Thin divider above attendee name.
	curY -= 6
	fmt.Fprintf(buf, "0.86 0.90 0.88 RG 0.7 w %.2f %.2f m %.2f %.2f l S\n", x+badgePadX, curY, x+badgeWidth-badgePadX, curY)

	// Prominent attendee name centered for fast on-site readability.
	name := firstNonEmpty(t.AttendeeName, "Peserta")
	nameSize, maxNameChars := badgeNameStyle(name)
	nameLines := wrapText(name, maxNameChars)
	if len(nameLines) > 2 {
		nameLines = nameLines[:2]
	}
	nameY := curY - 30
	if len(nameLines) == 1 {
		nameY = curY - 36
	}
	for _, line := range nameLines {
		writeCenteredInBox(buf, "F2", nameSize, 0.05, 0.15, 0.14, x, badgeWidth, nameY, line)
		nameY -= nameSize + 4
	}

	// Compact session / area / gate metadata line(s).
	metaLines := buildBadgeMetaLines(t)
	metaY := curY - 82
	if len(nameLines) == 1 {
		metaY = curY - 72
	}
	for _, line := range metaLines {
		writeCenteredInBox(buf, "F2", 8.0, accent.R, accent.G, accent.B, x, badgeWidth, metaY, truncateText(line, 34))
		metaY -= 12
	}

	// Divider before QR / manual code section.
	qrSectionTop := y + 148
	fmt.Fprintf(buf, "0.86 0.90 0.88 RG 0.7 w %.2f %.2f m %.2f %.2f l S\n", x+badgePadX, qrSectionTop, x+badgeWidth-badgePadX, qrSectionTop)

	token := strings.TrimSpace(t.Token)
	codeText := strings.TrimSpace(t.Code)
	if token != "" {
		qr, err := qrcode.New(token, qrcode.Medium)
		if err != nil {
			return err
		}
		qr.DisableBorder = false
		qrX := x + (badgeWidth-badgeQRSize)/2
		qrY := y + 44
		drawVectorQR(buf, qr.Bitmap(), qrX, qrY, badgeQRSize)
		if codeText != "" {
			writeCenteredInBox(buf, "F3", 10.5, 0.08, 0.22, 0.20, x, badgeWidth, y+28, codeText)
		}
	} else {
		drawLegacyBadgeCode(buf, x, y, codeText)
	}

	// Organizer footer.
	footer := orgName
	if contact := strings.TrimSpace(t.OrganizerContact); contact != "" {
		footer = orgName + " - " + contact
	}
	writeCenteredInBox(buf, "F1", 6.5, 0.48, 0.56, 0.54, x, badgeWidth, y+11, truncateText(footer, 44))
	return nil
}

func drawLegacyBadgeCode(buf *bytes.Buffer, x, y float64, codeText string) {
	if codeText == "" {
		writeCenteredInBox(buf, "F1", 8.0, 0.45, 0.54, 0.52, x, badgeWidth, y+86, "QR belum tersedia")
		return
	}
	writeCenteredInBox(buf, "F1", 7.5, 0.42, 0.52, 0.50, x, badgeWidth, y+98, "KODE MANUAL CHECK-IN")
	writeCenteredInBox(buf, "F3", 15.0, 0.08, 0.22, 0.20, x, badgeWidth, y+74, codeText)
}

func drawCutGuides(buf *bytes.Buffer, x, y, w, h float64) {
	// Dashed border along badge perimeter.
	fmt.Fprintf(buf, "0.62 0.68 0.66 RG 0.75 w [4 3] 0 d %.2f %.2f %.2f %.2f re S [] 0 d\n", x, y, w, h)
	// Short corner crop ticks outside the cut line.
	tick := 6.0
	gap := 3.0
	fmt.Fprintf(buf, "0.40 0.46 0.44 RG 0.6 w\n")
	// Bottom-left
	fmt.Fprintf(buf, "%.2f %.2f m %.2f %.2f l S %.2f %.2f m %.2f %.2f l S\n", x-gap-tick, y, x-gap, y, x, y-gap-tick, x, y-gap)
	// Bottom-right
	fmt.Fprintf(buf, "%.2f %.2f m %.2f %.2f l S %.2f %.2f m %.2f %.2f l S\n", x+w+gap, y, x+w+gap+tick, y, x+w, y-gap-tick, x+w, y-gap)
	// Top-left
	fmt.Fprintf(buf, "%.2f %.2f m %.2f %.2f l S %.2f %.2f m %.2f %.2f l S\n", x-gap-tick, y+h, x-gap, y+h, x, y+h+gap, x, y+h+gap+tick)
	// Top-right
	fmt.Fprintf(buf, "%.2f %.2f m %.2f %.2f l S %.2f %.2f m %.2f %.2f l S\n", x+w+gap, y+h, x+w+gap+tick, y+h, x+w, y+h+gap, x+w, y+h+gap+tick)
}

func badgeNameStyle(name string) (float64, int) {
	n := utf8.RuneCountInString(sanitizeText(name))
	switch {
	case n <= 16:
		return 20.0, 16
	case n <= 28:
		return 16.5, 20
	default:
		return 14.0, 24
	}
}

func buildBadgeMetaLines(t TicketData) []string {
	var lines []string
	if s := strings.TrimSpace(t.SessionTitle); s != "" {
		lines = append(lines, "Sesi: "+s)
	}
	var areaGate []string
	if a := FormatArea(t.Area); a != "" {
		areaGate = append(areaGate, a)
	}
	if g := strings.TrimSpace(t.Gate); g != "" {
		areaGate = append(areaGate, "Gerbang: "+g)
	}
	if len(areaGate) > 0 {
		lines = append(lines, strings.Join(areaGate, " - "))
	}
	return lines
}

func writeCenteredInBox(buf *bytes.Buffer, font string, size, r, g, b, boxX, boxW, y float64, text string) {
	clean := sanitizeText(text)
	if clean == "" {
		return
	}
	estWidth := estimateTextWidth(font, clean, size)
	x := boxX + (boxW-estWidth)/2
	minX := boxX + badgePadX
	if x < minX {
		x = minX
	}
	writeText(buf, font, size, r, g, b, x, y, clean)
}

func truncateText(input string, maxLen int) string {
	clean := []rune(sanitizeText(input))
	if maxLen <= 3 || len(clean) <= maxLen {
		return string(clean)
	}
	return strings.TrimSpace(string(clean[:maxLen-3])) + "..."
}
