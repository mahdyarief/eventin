package ticketpdf

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

const qrZipImageSize = 512

// RenderQRZip returns a ZIP archive containing one PNG QR image per ticket.
func RenderQRZip(tickets []TicketData) ([]byte, error) {
	if len(tickets) == 0 {
		return nil, ErrNoTickets
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i, ticket := range tickets {
		if strings.TrimSpace(ticket.Token) == "" {
			_ = zw.Close()
			return nil, fmt.Errorf("tiket #%d tidak memiliki token QR", i+1)
		}
		png, err := qrcode.Encode(ticket.Token, qrcode.Medium, qrZipImageSize)
		if err != nil {
			_ = zw.Close()
			return nil, fmt.Errorf("gagal membuat QR tiket #%d: %w", i+1, err)
		}
		namePart := SafeFilename(ticket.AttendeeName, "peserta")
		codePart := SafeFilename(ticket.Code, fmt.Sprintf("tiket-%d", i+1))
		filename := fmt.Sprintf("%03d-%s-%s.png", i+1, strings.ToUpper(codePart), namePart)

		w, err := zw.Create(filename)
		if err != nil {
			_ = zw.Close()
			return nil, err
		}
		if _, err := w.Write(png); err != nil {
			_ = zw.Close()
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
