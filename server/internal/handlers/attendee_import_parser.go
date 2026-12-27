package handlers

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

const (
	maxImportFileBytes     = 5 << 20  // 5 MB compressed upload limit
	maxImportUnpackedBytes = 20 << 20 // 20 MB guard against XLSX zip bombs
	maxImportRows          = 2000
)

type importColumnMap struct {
	name  int
	email int
	phone int
}

var (
	nameAliases = map[string]struct{}{
		"name": {}, "nama": {}, "nama lengkap": {}, "full name": {}, "fullname": {},
	}
	emailAliases = map[string]struct{}{
		"email": {}, "e-mail": {}, "alamat email": {}, "surel": {},
	}
	phoneAliases = map[string]struct{}{
		"phone": {}, "telepon": {}, "telp": {}, "no telp": {}, "no hp": {}, "hp": {},
		"whatsapp": {}, "wa": {}, "no whatsapp": {}, "nomor whatsapp": {}, "nomor telepon": {},
	}
)

func parseImportFile(filename string, raw []byte) ([]models.AttendeeImportRow, error) {
	if len(raw) == 0 {
		return nil, apperr.New(apperr.KindBadRequest, "File impor kosong.")
	}
	if len(raw) > maxImportFileBytes {
		return nil, apperr.New(apperr.KindBadRequest, "Ukuran file maksimal 5 MB.")
	}

	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".csv":
		records, err := parseCSVRecords(raw)
		if err != nil {
			return nil, err
		}
		return mapImportRecords(records)
	case ".xlsx":
		records, err := parseXLSXRecords(raw)
		if err != nil {
			return nil, err
		}
		return mapImportRecords(records)
	default:
		return nil, apperr.New(apperr.KindBadRequest, "Format file harus .csv atau .xlsx.")
	}
}

func parseCSVRecords(raw []byte) ([][]string, error) {
	content := strings.TrimPrefix(string(raw), "\ufeff")
	if strings.TrimSpace(content) == "" {
		return nil, apperr.New(apperr.KindBadRequest, "File CSV kosong.")
	}
	firstLine := content
	if idx := strings.IndexAny(content, "\r\n"); idx >= 0 {
		firstLine = content[:idx]
	}
	reader := csv.NewReader(strings.NewReader(content))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	if strings.Count(firstLine, ";") > strings.Count(firstLine, ",") {
		reader.Comma = ';'
	}
	records, err := reader.ReadAll()
	if err != nil {
		return nil, apperr.New(apperr.KindBadRequest, "Format CSV tidak valid.")
	}
	return records, nil
}

func mapImportRecords(records [][]string) ([]models.AttendeeImportRow, error) {
	if len(records) < 2 {
		return nil, apperr.New(apperr.KindBadRequest, "File harus berisi baris header dan minimal satu data peserta.")
	}
	cols, err := detectImportColumns(records[0])
	if err != nil {
		return nil, err
	}
	rows := make([]models.AttendeeImportRow, 0, len(records)-1)
	for i, record := range records[1:] {
		if isBlankRecord(record) {
			continue
		}
		if len(rows) >= maxImportRows {
			return nil, apperr.New(apperr.KindBadRequest, "Maksimal 2000 baris peserta per impor.")
		}
		rows = append(rows, models.AttendeeImportRow{
			Row:   i + 2,
			Name:  cellAt(record, cols.name),
			Email: cellAt(record, cols.email),
			Phone: cellAt(record, cols.phone),
		})
	}
	if len(rows) == 0 {
		return nil, apperr.New(apperr.KindBadRequest, "Tidak ada baris data peserta di dalam file.")
	}
	return rows, nil
}

func detectImportColumns(header []string) (importColumnMap, error) {
	cols := importColumnMap{name: -1, email: -1, phone: -1}
	for i, cell := range header {
		key := normalizeHeader(cell)
		if _, ok := nameAliases[key]; ok && cols.name == -1 {
			cols.name = i
			continue
		}
		if _, ok := emailAliases[key]; ok && cols.email == -1 {
			cols.email = i
			continue
		}
		if _, ok := phoneAliases[key]; ok && cols.phone == -1 {
			cols.phone = i
		}
	}
	if cols.name == -1 || cols.email == -1 {
		return cols, apperr.New(apperr.KindBadRequest, "Header wajib memuat kolom nama (name/nama) dan email.")
	}
	return cols, nil
}

func normalizeHeader(raw string) string {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "\ufeff")
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, ".", " ")
	s = strings.ReplaceAll(s, "_", " ")
	return strings.Join(strings.Fields(s), " ")
}

func cellAt(record []string, idx int) string {
	if idx < 0 || idx >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[idx])
}

func isBlankRecord(record []string) bool {
	for _, cell := range record {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func parseXLSXRecords(raw []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, apperr.New(apperr.KindBadRequest, "File Excel (.xlsx) tidak valid.")
	}
	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		files[f.Name] = f
	}
	shared, err := readSharedStrings(files["xl/sharedStrings.xml"])
	if err != nil {
		return nil, err
	}
	sheetPath := firstSheetPath(files)
	sheetFile, ok := files[sheetPath]
	if !ok {
		return nil, apperr.New(apperr.KindBadRequest, "Sheet pertama pada file Excel tidak ditemukan.")
	}
	sheetData, err := readZipEntry(sheetFile)
	if err != nil {
		return nil, err
	}
	return decodeWorksheetRows(sheetData, shared)
}

func readZipEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, apperr.New(apperr.KindBadRequest, "Gagal membaca isi file Excel.")
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, maxImportUnpackedBytes+1))
	if err != nil {
		return nil, apperr.New(apperr.KindBadRequest, "Gagal membaca isi file Excel.")
	}
	if len(data) > maxImportUnpackedBytes {
		return nil, apperr.New(apperr.KindBadRequest, "Isi file Excel terlalu besar.")
	}
	return data, nil
}

type xlsxSharedStrings struct {
	Items []struct {
		Text string `xml:"t"`
		Runs []struct {
			Text string `xml:"t"`
		} `xml:"r"`
	} `xml:"si"`
}

func readSharedStrings(f *zip.File) ([]string, error) {
	if f == nil {
		return nil, nil
	}
	data, err := readZipEntry(f)
	if err != nil {
		return nil, err
	}
	var ss xlsxSharedStrings
	if err := xml.Unmarshal(data, &ss); err != nil {
		return nil, apperr.New(apperr.KindBadRequest, "Gagal membaca teks pada file Excel.")
	}
	out := make([]string, len(ss.Items))
	for i, item := range ss.Items {
		if len(item.Runs) == 0 {
			out[i] = item.Text
			continue
		}
		var b strings.Builder
		for _, run := range item.Runs {
			b.WriteString(run.Text)
		}
		out[i] = b.String()
	}
	return out, nil
}

func firstSheetPath(files map[string]*zip.File) string {
	const fallback = "xl/worksheets/sheet1.xml"
	wbFile, ok := files["xl/workbook.xml"]
	if !ok {
		return fallback
	}
	relsFile, ok := files["xl/_rels/workbook.xml.rels"]
	if !ok {
		return fallback
	}
	wbData, err := readZipEntry(wbFile)
	if err != nil {
		return fallback
	}
	relsData, err := readZipEntry(relsFile)
	if err != nil {
		return fallback
	}
	var wb struct {
		Sheets []struct {
			RID string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	if xml.Unmarshal(wbData, &wb) != nil || len(wb.Sheets) == 0 {
		return fallback
	}
	var rels struct {
		Items []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	if xml.Unmarshal(relsData, &rels) != nil {
		return fallback
	}
	for _, rel := range rels.Items {
		if rel.ID != wb.Sheets[0].RID {
			continue
		}
		target := strings.TrimPrefix(rel.Target, "/")
		if strings.HasPrefix(target, "xl/") {
			return target
		}
		return "xl/" + target
	}
	return fallback
}

type xlsxWorksheet struct {
	Rows []struct {
		Cells []struct {
			Ref    string `xml:"r,attr"`
			Type   string `xml:"t,attr"`
			Value  string `xml:"v"`
			Inline struct {
				Text string `xml:"t"`
				Runs []struct {
					Text string `xml:"t"`
				} `xml:"r"`
			} `xml:"is"`
		} `xml:"c"`
	} `xml:"sheetData>row"`
}

func decodeWorksheetRows(data []byte, shared []string) ([][]string, error) {
	var ws xlsxWorksheet
	if err := xml.Unmarshal(data, &ws); err != nil {
		return nil, apperr.New(apperr.KindBadRequest, "Gagal membaca baris pada file Excel.")
	}
	records := make([][]string, 0, len(ws.Rows))
	for _, row := range ws.Rows {
		var record []string
		for _, cell := range row.Cells {
			colIdx := columnIndex(cell.Ref, len(record))
			if colIdx >= len(record) {
				grown := make([]string, colIdx+1)
				copy(grown, record)
				record = grown
			}
			record[colIdx] = resolveCellValue(cell.Type, cell.Value, cell.Inline.Text, cell.Inline.Runs, shared)
		}
		records = append(records, record)
	}
	return records, nil
}

func resolveCellValue(cellType, value, inlineText string, inlineRuns []struct {
	Text string `xml:"t"`
}, shared []string) string {
	switch cellType {
	case "s":
		idx, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || idx < 0 || idx >= len(shared) {
			return ""
		}
		return shared[idx]
	case "inlineStr":
		if len(inlineRuns) == 0 {
			return inlineText
		}
		var b strings.Builder
		for _, run := range inlineRuns {
			b.WriteString(run.Text)
		}
		return b.String()
	default:
		return value
	}
}

func columnIndex(ref string, fallback int) int {
	if ref == "" {
		return fallback
	}
	idx := 0
	found := false
	for _, ch := range ref {
		if !unicode.IsLetter(ch) {
			break
		}
		found = true
		idx = idx*26 + int(unicode.ToUpper(ch)-'A'+1)
	}
	if !found {
		return fallback
	}
	return idx - 1
}
