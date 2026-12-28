package handlers

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib/permission"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

const xlsxContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

func safeSpreadsheetCell(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + value
	}
	if value != "" && (value[0] == '\t' || value[0] == '\r') {
		return "'" + value
	}
	return value
}

func attendeeStatusLabel(status string) string {
	switch status {
	case repositories.AttendeeStatusCheckedIn:
		return "Hadir"
	case repositories.AttendeeStatusRevoked:
		return "Dibatalkan"
	default:
		return "Belum hadir"
	}
}

func formatEnteredAt(checkedAt *time.Time, loc *time.Location) string {
	if checkedAt == nil {
		return ""
	}
	return checkedAt.In(loc).Format(time.RFC3339)
}

func (h *EventHandler) Export(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesExport)
	if err != nil {
		return err
	}
	people, err := h.repo().Attendees(c.Context(), e.ID, repositories.AttendeeFilter{})
	if err != nil {
		return err
	}
	loc, err := time.LoadLocation(e.Timezone)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	if err = writer.Write([]string{"Nama", "Email", "WhatsApp", "Waktu masuk", "Gerbang"}); err != nil {
		return err
	}
	for _, p := range people {
		row := []string{
			safeSpreadsheetCell(p.Name),
			safeSpreadsheetCell(p.Email),
			safeSpreadsheetCell(p.Phone),
			formatEnteredAt(p.CheckedAt, loc),
			safeSpreadsheetCell(p.Gate),
		}
		if err = writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	if err = writer.Error(); err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	c.Attachment(e.Slug + ".csv")
	c.Set("Content-Type", "text/csv; charset=utf-8")
	return c.Send(buf.Bytes())
}

func (h *EventHandler) ExportXLSX(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesExport)
	if err != nil {
		return err
	}
	people, err := h.repo().Attendees(c.Context(), e.ID, repositories.AttendeeFilter{})
	if err != nil {
		return err
	}
	loc, err := time.LoadLocation(e.Timezone)
	if err != nil {
		return err
	}
	rows := buildXLSXAttendeeRows(people, loc)
	data, err := encodeXLSX(rows)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	c.Attachment(e.Slug + ".xlsx")
	c.Set("Content-Type", xlsxContentType)
	return c.Send(data)
}

func buildXLSXAttendeeRows(people []models.Attendee, loc *time.Location) [][]string {
	rows := make([][]string, 0, len(people)+1)
	rows = append(rows, []string{"Nama", "Email", "WhatsApp", "Status", "Waktu masuk", "Gerbang"})
	for _, p := range people {
		rows = append(rows, []string{
			safeSpreadsheetCell(p.Name),
			safeSpreadsheetCell(p.Email),
			safeSpreadsheetCell(p.Phone),
			attendeeStatusLabel(p.Status),
			formatEnteredAt(p.CheckedAt, loc),
			safeSpreadsheetCell(p.Gate),
		})
	}
	return rows
}

func excelColumnRef(index int) string {
	var out strings.Builder
	for n := index + 1; n > 0; n = (n - 1) / 26 {
		out.WriteByte(byte('A' + (n-1)%26))
	}
	raw := []byte(out.String())
	for i, j := 0, len(raw)-1; i < j; i, j = i+1, j-1 {
		raw[i], raw[j] = raw[j], raw[i]
	}
	return string(raw)
}

func buildSheetXML(rows [][]string) (string, error) {
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	buf.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for rIdx, row := range rows {
		fmt.Fprintf(&buf, `<row r="%d">`, rIdx+1)
		for cIdx, cell := range row {
			ref := fmt.Sprintf("%s%d", excelColumnRef(cIdx), rIdx+1)
			var escaped bytes.Buffer
			if err := xml.EscapeText(&escaped, []byte(cell)); err != nil {
				return "", err
			}
			// inlineStr avoids sharedStrings indirection and never emits a formula element.
			fmt.Fprintf(&buf, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, escaped.String())
		}
		buf.WriteString(`</row>`)
	}
	buf.WriteString(`</sheetData></worksheet>`)
	return buf.String(), nil
}

func encodeXLSX(rows [][]string) ([]byte, error) {
	sheetXML, err := buildSheetXML(rows)
	if err != nil {
		return nil, err
	}
	entries := []struct {
		name    string
		content string
	}{
		{
			name: "[Content_Types].xml",
			content: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
				`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
				`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
				`<Default Extension="xml" ContentType="application/xml"/>` +
				`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
				`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
				`</Types>`,
		},
		{
			name: "_rels/.rels",
			content: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
				`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
				`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>` +
				`</Relationships>`,
		},
		{
			name: "xl/workbook.xml",
			content: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
				`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
				`<sheets><sheet name="Peserta" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		},
		{
			name: "xl/_rels/workbook.xml.rels",
			content: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
				`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
				`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>` +
				`</Relationships>`,
		},
		{
			name:    "xl/worksheets/sheet1.xml",
			content: sheetXML,
		},
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, entry := range entries {
		w, err := zw.Create(entry.name)
		if err != nil {
			_ = zw.Close()
			return nil, err
		}
		if _, err := w.Write([]byte(entry.content)); err != nil {
			_ = zw.Close()
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
