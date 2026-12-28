package handlers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestValidateMaterialText(t *testing.T) {
	t.Run("accepts valid recording HTTPS URL", func(t *testing.T) {
		got, err := validateMaterialText(materialFields{
			Title:        "  Rekaman Sesi 1  ",
			Description:  "  Ringkasan kajian  ",
			MaterialType: "RECORDING",
			AccessPolicy: "CATCH_UP",
			ExternalURL:  " https://youtube.com/watch?v=abc ",
			SortOrder:    2,
		}, models.MaterialAccessAttended)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Title != "Rekaman Sesi 1" || got.MaterialType != models.MaterialTypeRecording {
			t.Fatalf("unexpected normalized fields: %+v", got)
		}
		if got.AccessPolicy != models.MaterialAccessCatchUp {
			t.Fatalf("unexpected access policy: %q", got.AccessPolicy)
		}
		if got.ExternalURL != "https://youtube.com/watch?v=abc" {
			t.Fatalf("unexpected url: %q", got.ExternalURL)
		}
	})

	cases := []struct {
		name string
		in   materialFields
	}{
		{"empty title", materialFields{MaterialType: "pdf", ExternalURL: "https://example.com/a.pdf"}},
		{"title too long", materialFields{Title: strings.Repeat("a", maxMaterialTitleRunes+1), MaterialType: "pdf", ExternalURL: "https://example.com/a.pdf"}},
		{"description too long", materialFields{Title: "A", Description: strings.Repeat("d", maxMaterialDescRunes+1), MaterialType: "pdf", ExternalURL: "https://example.com/a.pdf"}},
		{"invalid type", materialFields{Title: "A", MaterialType: "audio", ExternalURL: "https://example.com/a.mp3"}},
		{"invalid access policy", materialFields{Title: "A", MaterialType: "pdf", AccessPolicy: "secret", ExternalURL: "https://example.com/a.pdf"}},
		{"http URL rejected", materialFields{Title: "A", MaterialType: "pdf", ExternalURL: "http://example.com/a.pdf"}},
		{"javascript URL rejected", materialFields{Title: "A", MaterialType: "recording", ExternalURL: "javascript:alert(1)"}},
		{"negative sort order", materialFields{Title: "A", MaterialType: "pdf", ExternalURL: "https://example.com/a.pdf", SortOrder: -1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := validateMaterialText(tc.in, models.MaterialAccessAttended); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestValidateMaterialSource(t *testing.T) {
	pdfURL := materialFields{MaterialType: models.MaterialTypePDF, ExternalURL: "https://example.com/m.pdf"}
	pdfEmpty := materialFields{MaterialType: models.MaterialTypePDF}
	recURL := materialFields{MaterialType: models.MaterialTypeRecording, ExternalURL: "https://example.com/v"}
	recEmpty := materialFields{MaterialType: models.MaterialTypeRecording}

	if err := validateMaterialSource(pdfURL, false, false); err != nil {
		t.Fatalf("expected pdf URL only valid: %v", err)
	}
	if err := validateMaterialSource(pdfEmpty, true, false); err != nil {
		t.Fatalf("expected pdf file only valid: %v", err)
	}
	if err := validateMaterialSource(pdfEmpty, false, true); err != nil {
		t.Fatalf("expected keeping existing pdf file valid: %v", err)
	}
	if err := validateMaterialSource(recURL, false, false); err != nil {
		t.Fatalf("expected recording URL valid: %v", err)
	}

	invalid := []struct {
		name             string
		fields           materialFields
		hasNewFile       bool
		keepExistingFile bool
	}{
		{"neither url nor file", pdfEmpty, false, false},
		{"both url and new file", pdfURL, true, false},
		{"recording with new file", recEmpty, true, false},
		{"recording keeping existing file", recEmpty, false, true},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateMaterialSource(tc.fields, tc.hasNewFile, tc.keepExistingFile); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestValidateMaterialPDFBytes(t *testing.T) {
	validPDF := []byte("%PDF-1.7\n1 0 obj\n<<>>\nendobj\n%%EOF\n")
	if err := validateMaterialPDFBytes(validPDF); err != nil {
		t.Fatalf("expected valid pdf: %v", err)
	}
	if err := validateMaterialPDFBytes(nil); err == nil {
		t.Fatal("expected error on empty pdf")
	}
	if err := validateMaterialPDFBytes([]byte("<html>not a pdf</html>")); err == nil {
		t.Fatal("expected error on non-pdf bytes")
	}
	oversized := make([]byte, maxMaterialPDFBytes+1)
	copy(oversized, validPDF)
	if err := validateMaterialPDFBytes(oversized); err == nil {
		t.Fatal("expected error on oversized pdf")
	}
}

func TestSafeDownloadFilename(t *testing.T) {
	if got := safeDownloadFilename("../evil/materi kajian.pdf"); got != "materi_kajian.pdf" {
		t.Fatalf("unexpected filename: %q", got)
	}
	if got := safeDownloadFilename("catatan"); got != "catatan.pdf" {
		t.Fatalf("unexpected filename: %q", got)
	}
	if got := safeDownloadFilename("   "); got != "materi.pdf" {
		t.Fatalf("unexpected filename: %q", got)
	}
}

func TestMaterialFileWriteAndRemove(t *testing.T) {
	dir := t.TempDir()
	name := uuid.NewString() + ".pdf"
	content := []byte("%PDF-1.4\n%%EOF\n")
	if err := writeMaterialFile(dir, name, content); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil || string(got) != string(content) {
		t.Fatalf("read mismatch: err=%v got=%q", err, string(got))
	}

	// Non-UUID filenames must never be deleted by removeMaterialFile.
	sentinel := filepath.Join(dir, "keep.pdf")
	if err := os.WriteFile(sentinel, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	removeMaterialFile(dir, "keep.pdf")
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("sentinel file should remain: %v", err)
	}

	removeMaterialFile(dir, name)
	if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
		t.Fatalf("expected material file removed, err=%v", err)
	}
}
