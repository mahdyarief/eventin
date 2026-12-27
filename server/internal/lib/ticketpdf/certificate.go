package ticketpdf

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	certPageWidth  = 841.89 // A4 landscape width in pt
	certPageHeight = 595.28 // A4 landscape height in pt
	certMargin     = 32.0
)

// ErrInvalidCertificate is returned when required certificate fields are missing.
var ErrInvalidCertificate = errors.New("data sertifikat belum lengkap")

// CertificateData holds every field rendered onto an attendance certificate PDF.
type CertificateData struct {
	OrganizerAppName  string
	OrganizerName     string
	OrganizerContact  string
	ThemeColor        string
	SeriesTitle       string
	SeriesDescription string
	AttendeeName      string
	AttendeeEmail     string
	AttendedCount     int
	TotalSessions     int
	AttendancePercent int
	ThresholdPercent  int
	CertificateNumber string
	IssuedAt          time.Time
	SignerName        string
	SignerTitle       string
}

// RenderCertificate generates a single-page A4 landscape attendance certificate PDF in pure Go.
func RenderCertificate(data CertificateData) ([]byte, error) {
	if strings.TrimSpace(data.AttendeeName) == "" || strings.TrimSpace(data.SeriesTitle) == "" {
		return nil, ErrInvalidCertificate
	}
	stream := buildCertificateStream(data)
	return assemblePDFWithSize([][]byte{stream}, certPageWidth, certPageHeight), nil
}

func buildCertificateStream(d CertificateData) []byte {
	accent := ParseHexColor(d.ThemeColor)
	orgName := firstNonEmpty(d.OrganizerName, d.OrganizerAppName, "Eventin")
	orgBrand := strings.ToUpper(firstNonEmpty(d.OrganizerAppName, orgName))
	centerX := certPageWidth / 2

	var buf bytes.Buffer

	// Soft off-white canvas.
	fmt.Fprintf(&buf, "0.99 0.995 0.992 rg 0 0 %.2f %.2f re f\n", certPageWidth, certPageHeight)

	// Outer accent border and inner hairline frame.
	fmt.Fprintf(&buf, "%.3f %.3f %.3f RG 4 w %.2f %.2f %.2f %.2f re S\n",
		accent.R, accent.G, accent.B,
		certMargin, certMargin, certPageWidth-2*certMargin, certPageHeight-2*certMargin)
	fmt.Fprintf(&buf, "0.78 0.84 0.82 RG 1 w %.2f %.2f %.2f %.2f re S\n",
		certMargin+10, certMargin+10, certPageWidth-2*(certMargin+10), certPageHeight-2*(certMargin+10))

	// Top decorative accent bar.
	fmt.Fprintf(&buf, "%.3f %.3f %.3f rg %.2f %.2f %.2f %.2f re f\n",
		accent.R, accent.G, accent.B,
		certMargin+10, certPageHeight-certMargin-26, certPageWidth-2*(certMargin+10), 16.0)

	// Organizer branding.
	writeCenteredTextBounded(&buf, "F2", 11, accent.R, accent.G, accent.B, centerX, certPageHeight-92, orgBrand, certMargin+32)
	writeCenteredTextBounded(&buf, "F1", 10, 0.36, 0.44, 0.42, centerX, certPageHeight-108, orgName, certMargin+32)

	// Certificate heading.
	writeCenteredTextBounded(&buf, "F2", 30, 0.08, 0.20, 0.18, centerX, certPageHeight-156, "SERTIFIKAT KEHADIRAN", certMargin+32)
	writeCenteredTextBounded(&buf, "F1", 11, 0.40, 0.49, 0.47, centerX, certPageHeight-180,
		fmt.Sprintf("No. %s", firstNonEmpty(d.CertificateNumber, "-")), certMargin+32)

	// Divider line.
	fmt.Fprintf(&buf, "%.3f %.3f %.3f RG 1.2 w %.2f %.2f m %.2f %.2f l S\n",
		accent.R, accent.G, accent.B, centerX-140, certPageHeight-198, centerX+140, certPageHeight-198)

	// Recipient block.
	writeCenteredTextBounded(&buf, "F1", 12, 0.32, 0.40, 0.38, centerX, certPageHeight-230, "Diberikan dengan hormat kepada:", certMargin+32)
	writeCenteredTextBounded(&buf, "F2", 28, 0.06, 0.17, 0.16, centerX, certPageHeight-270, d.AttendeeName, certMargin+48)

	// Name underline.
	fmt.Fprintf(&buf, "0.72 0.79 0.76 RG 0.9 w %.2f %.2f m %.2f %.2f l S\n",
		centerX-220, certPageHeight-282, centerX+220, certPageHeight-282)

	// Body citation.
	writeCenteredTextBounded(&buf, "F1", 12, 0.28, 0.37, 0.35, centerX, certPageHeight-314,
		"Telah aktif berpartisipasi dalam rangkaian kajian berseri:", certMargin+40)

	titleLines := wrapText(d.SeriesTitle, 58)
	if len(titleLines) > 2 {
		titleLines = titleLines[:2]
	}
	titleY := certPageHeight - 344
	for _, line := range titleLines {
		writeCenteredTextBounded(&buf, "F2", 18, accent.R, accent.G, accent.B, centerX, titleY, line, certMargin+40)
		titleY -= 24
	}

	// Attendance achievement summary pill.
	summary := fmt.Sprintf("Kehadiran: %d dari %d pertemuan (%d%%) - Memenuhi ambang minimal %d%%",
		d.AttendedCount, d.TotalSessions, d.AttendancePercent, d.ThresholdPercent)
	boxW := 490.0
	boxH := 30.0
	boxX := centerX - boxW/2
	boxY := titleY - 34
	fmt.Fprintf(&buf, "0.93 0.96 0.95 rg %.2f %.2f %.2f %.2f re f\n", boxX, boxY, boxW, boxH)
	fmt.Fprintf(&buf, "0.76 0.85 0.82 RG 0.8 w %.2f %.2f %.2f %.2f re S\n", boxX, boxY, boxW, boxH)
	writeCenteredTextBounded(&buf, "F2", 11, 0.08, 0.25, 0.22, centerX, boxY+11, summary, certMargin+32)

	// Bottom row: issue date (left) & signer (right).
	bottomY := certMargin + 78
	issuedStr := "-"
	if !d.IssuedAt.IsZero() {
		issuedStr = d.IssuedAt.UTC().Format("02 Jan 2006")
	}
	writeText(&buf, "F1", 9.5, 0.40, 0.49, 0.47, certMargin+56, bottomY+32, "Diterbitkan pada")
	writeText(&buf, "F2", 11.5, 0.10, 0.22, 0.20, certMargin+56, bottomY+14, issuedStr)

	signerX := certPageWidth - certMargin - 230
	signerName := firstNonEmpty(d.SignerName, orgName)
	signerTitle := firstNonEmpty(d.SignerTitle, "Penyelenggara")
	fmt.Fprintf(&buf, "0.60 0.68 0.66 RG 0.8 w %.2f %.2f m %.2f %.2f l S\n",
		signerX, bottomY+12, signerX+174, bottomY+12)
	writeText(&buf, "F2", 11.5, 0.10, 0.22, 0.20, signerX, bottomY-4, signerName)
	writeText(&buf, "F1", 9.5, 0.40, 0.49, 0.47, signerX, bottomY-18, signerTitle)

	// Footer contact.
	footer := orgName
	if c := strings.TrimSpace(d.OrganizerContact); c != "" {
		footer = orgName + " - " + c
	}
	writeCenteredTextBounded(&buf, "F1", 8.5, 0.46, 0.54, 0.52, centerX, certMargin+22, footer, certMargin+32)

	return buf.Bytes()
}

func writeCenteredTextBounded(buf *bytes.Buffer, font string, size, r, g, b, centerX, y float64, text string, minX float64) {
	clean := sanitizeText(text)
	factor := 0.52
	if font == "F3" {
		factor = 0.60
	}
	if font == "F2" {
		factor = 0.55
	}
	estWidth := float64(len(clean)) * size * factor
	x := centerX - estWidth/2
	if x < minX {
		x = minX
	}
	writeText(buf, font, size, r, g, b, x, y, clean)
}
