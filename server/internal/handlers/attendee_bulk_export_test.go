package handlers

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
	"eventin/internal/repositories"
)

func TestSafeSpreadsheetCell(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  string
	}{
		{"Budi Santoso", "Budi Santoso"},
		{"=SUM(A1:A2)", "'=SUM(A1:A2)"},
		{"  +1234", "'  +1234"},
		{"-10", "'-10"},
		{"@cmd|' /C calc'!A0", "'@cmd|' /C calc'!A0"},
		{"\t=1+1", "'\t=1+1"},
		{"\r=1+1", "'\r=1+1"},
		{"", ""},
	} {
		if got := safeSpreadsheetCell(tc.input); got != tc.want {
			t.Fatalf("safeSpreadsheetCell(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestExcelColumnRef(t *testing.T) {
	for _, tc := range []struct {
		idx  int
		want string
	}{
		{0, "A"},
		{1, "B"},
		{25, "Z"},
		{26, "AA"},
		{27, "AB"},
		{51, "AZ"},
		{52, "BA"},
	} {
		if got := excelColumnRef(tc.idx); got != tc.want {
			t.Fatalf("excelColumnRef(%d) = %q, want %q", tc.idx, got, tc.want)
		}
	}
}

func TestEncodeXLSXRoundTripAndFormulaSafety(t *testing.T) {
	checkedAt := time.Date(2026, 12, 27, 9, 30, 0, 0, time.UTC)
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	people := []models.Attendee{
		{
			ID: uuid.New(),
			Registration: models.Registration{
				Name:  "=HYPERLINK(\"http://evil\",\"Klik\")",
				Email: "amina@example.com",
				Phone: "+628123456789",
			},
			CheckedAt: &checkedAt,
			Gate:      "Utama & A",
			Status:    repositories.AttendeeStatusCheckedIn,
		},
		{
			ID: uuid.New(),
			Registration: models.Registration{
				Name:  "Budi",
				Email: "budi@example.com",
				Phone: "0811111111",
			},
			Status: repositories.AttendeeStatusRevoked,
		},
	}

	raw, err := encodeXLSX(buildXLSXAttendeeRows(people, loc))
	if err != nil {
		t.Fatalf("encodeXLSX: %v", err)
	}

	// Ensure worksheet XML never emits a formula element.
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("open xlsx zip: %v", err)
	}
	var sheetContent string
	for _, f := range zr.File {
		if f.Name == "xl/worksheets/sheet1.xml" {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				t.Fatal(err)
			}
			sheetContent = string(b)
		}
	}
	if strings.Contains(sheetContent, "<f") {
		t.Fatalf("worksheet XML must not contain formula tags: %s", sheetContent)
	}

	records, err := parseXLSXRecords(raw)
	if err != nil {
		t.Fatalf("parseXLSXRecords: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("expected 3 rows (header + 2 attendees), got %d: %+v", len(records), records)
	}
	if got := records[0]; strings.Join(got, "|") != "Nama|Email|WhatsApp|Status|Waktu masuk|Gerbang" {
		t.Fatalf("unexpected header: %+v", got)
	}
	if records[1][0] != "'=HYPERLINK(\"http://evil\",\"Klik\")" {
		t.Fatalf("formula name not escaped: %q", records[1][0])
	}
	if records[1][2] != "'+628123456789" {
		t.Fatalf("leading plus phone not escaped: %q", records[1][2])
	}
	if records[1][3] != "Hadir" || records[1][5] != "Utama & A" {
		t.Fatalf("unexpected attendee row: %+v", records[1])
	}
	if records[2][3] != "Dibatalkan" {
		t.Fatalf("unexpected second attendee status: %+v", records[2])
	}
}

func TestValidateBulkRequest(t *testing.T) {
	id1 := uuid.New()
	id2 := uuid.New()

	action, ids, err := validateBulkRequest(attendeeBulkRequest{
		Action:          " REVOKE ",
		RegistrationIDs: []string{id1.String(), id1.String(), id2.String()},
	})
	if err != nil {
		t.Fatalf("expected valid request, got %v", err)
	}
	if action != bulkActionRevoke || len(ids) != 2 {
		t.Fatalf("unexpected result: action=%q ids=%v", action, ids)
	}

	overLimit := make([]string, maxBulkAttendees+1)
	for i := range overLimit {
		overLimit[i] = uuid.New().String()
	}

	for _, tc := range []struct {
		name string
		req  attendeeBulkRequest
	}{
		{"invalid action", attendeeBulkRequest{Action: "delete", RegistrationIDs: []string{id1.String()}}},
		{"empty ids", attendeeBulkRequest{Action: "revoke", RegistrationIDs: nil}},
		{"bad uuid", attendeeBulkRequest{Action: "resend", RegistrationIDs: []string{"not-a-uuid"}}},
		{"nil uuid", attendeeBulkRequest{Action: "revoke", RegistrationIDs: []string{uuid.Nil.String()}}},
		{"over limit", attendeeBulkRequest{Action: "revoke", RegistrationIDs: overLimit}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := validateBulkRequest(tc.req); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}
