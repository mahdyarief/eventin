package repositories

import (
	"strings"
	"testing"

	"eventin/internal/models"
)

func TestClassifyImportRows(t *testing.T) {
	existing := map[string]struct{}{"existing@example.com": {}}
	input := []models.AttendeeImportRow{
		{Row: 2, Name: "Sudah Ada", Email: "EXISTING@example.com", Phone: "0811"},
		{Row: 3, Name: "", Email: "noname@example.com"},
		{Row: 4, Name: "Email Salah", Email: "bukan-email"},
		{Row: 5, Name: "Valid Satu", Email: "satu@example.com", Phone: "0812"},
		{Row: 6, Name: "Duplikat File", Email: "SATU@example.com"},
		{Row: 7, Name: "Valid Dua", Email: "dua@example.com"},
		{Row: 8, Name: "Lebih Kuota", Email: "tiga@example.com"},
	}

	summary := classifyImportRows("peserta.csv", input, 3, 1, existing)
	if summary.TotalRows != 7 || summary.Remaining != 2 {
		t.Fatalf("unexpected totals: %+v", summary)
	}
	if summary.ValidCount != 2 || summary.DuplicateCount != 2 || summary.InvalidCount != 2 || summary.OverQuotaCount != 1 {
		t.Fatalf("unexpected counts: %+v", summary)
	}
	want := []string{
		ImportStatusDuplicateExisting,
		ImportStatusInvalid,
		ImportStatusInvalid,
		ImportStatusValid,
		ImportStatusDuplicateFile,
		ImportStatusValid,
		ImportStatusOverQuota,
	}
	for i, status := range want {
		if summary.Rows[i].Status != status {
			t.Fatalf("row %d: want %s, got %s (%s)", summary.Rows[i].Row, status, summary.Rows[i].Status, summary.Rows[i].Reason)
		}
	}
}

func TestActiveImportRegistrationsCountSQL(t *testing.T) {
	if !strings.Contains(activeImportRegistrationsCountSQL, "cancelled_at IS NULL") {
		t.Fatalf("expected query to exclude cancelled registrations: %s", activeImportRegistrationsCountSQL)
	}
	if !strings.Contains(activeImportRegistrationsCountSQL, "approval_status IN ('pending','approved')") {
		t.Fatalf("expected query to count only pending/approved registrations: %s", activeImportRegistrationsCountSQL)
	}
}
