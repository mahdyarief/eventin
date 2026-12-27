package handlers

import (
	"archive/zip"
	"bytes"
	"testing"
)

func buildTestXLSX(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create zip entry %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("write zip entry %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buf.Bytes()
}

func TestParseImportFileCSV(t *testing.T) {
	csvData := "\ufeffNama Lengkap;Alamat Email;Nomor WhatsApp\n" +
		"Ahmad Fauzi;ahmad@example.com;08123456789\n" +
		";;\n" +
		"Siti Aminah;siti@example.com;\n"

	rows, err := parseImportFile("peserta.csv", []byte(csvData))
	if err != nil {
		t.Fatalf("parseImportFile csv failed: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	if rows[0].Row != 2 || rows[0].Name != "Ahmad Fauzi" || rows[0].Email != "ahmad@example.com" || rows[0].Phone != "08123456789" {
		t.Fatalf("unexpected row 0: %+v", rows[0])
	}
	if rows[1].Row != 4 || rows[1].Name != "Siti Aminah" || rows[1].Email != "siti@example.com" || rows[1].Phone != "" {
		t.Fatalf("unexpected row 1: %+v", rows[1])
	}
}

func TestParseImportFileXLSX(t *testing.T) {
	raw := buildTestXLSX(t, map[string]string{
		"xl/sharedStrings.xml": `<?xml version="1.0" encoding="UTF-8"?>
<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <si><t>Name</t></si>
  <si><t>Email</t></si>
  <si><t>WhatsApp</t></si>
  <si><t>Budi Santoso</t></si>
  <si><t>budi@example.com</t></si>
</sst>`,
		"xl/worksheets/sheet1.xml": `<?xml version="1.0" encoding="UTF-8"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <sheetData>
    <row r="1">
      <c r="A1" t="s"><v>0</v></c>
      <c r="B1" t="s"><v>1</v></c>
      <c r="C1" t="s"><v>2</v></c>
    </row>
    <row r="2">
      <c r="A2" t="s"><v>3</v></c>
      <c r="B2" t="s"><v>4</v></c>
      <c r="C2"><v>0812999888</v></c>
    </row>
    <row r="3">
      <c r="A3" t="inlineStr"><is><t>Dewi Lestari</t></is></c>
      <c r="B3" t="inlineStr"><is><t>dewi@example.com</t></is></c>
    </row>
  </sheetData>
</worksheet>`,
	})

	rows, err := parseImportFile("peserta.xlsx", raw)
	if err != nil {
		t.Fatalf("parseImportFile xlsx failed: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	if rows[0].Name != "Budi Santoso" || rows[0].Email != "budi@example.com" || rows[0].Phone != "0812999888" {
		t.Fatalf("unexpected row 0: %+v", rows[0])
	}
	if rows[1].Name != "Dewi Lestari" || rows[1].Email != "dewi@example.com" || rows[1].Phone != "" {
		t.Fatalf("unexpected row 1: %+v", rows[1])
	}
}

func TestParseImportFileErrors(t *testing.T) {
	if _, err := parseImportFile("peserta.txt", []byte("name,email\nA,a@b.com")); err == nil {
		t.Fatal("expected error for unsupported extension")
	}
	if _, err := parseImportFile("peserta.csv", []byte("nama,hp\nAhmad,08123")); err == nil {
		t.Fatal("expected error for missing email header")
	}
	if _, err := parseImportFile("peserta.csv", []byte("name,email\n")); err == nil {
		t.Fatal("expected error for header-only file")
	}
	if _, err := parseImportFile("peserta.xlsx", []byte("not-a-zip")); err == nil {
		t.Fatal("expected error for corrupt xlsx")
	}
}
