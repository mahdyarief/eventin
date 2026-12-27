package handlers

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestValidateVolunteerInput(t *testing.T) {
	got, err := validateVolunteerInput(models.VolunteerInput{
		Name:   "  Ahmad Fauzi  ",
		Phone:  " 08123456789 ",
		Email:  "  AHMAD@Example.COM ",
		Role:   "  Registrasi ",
		Status: "",
		Notes:  "  Siap pagi ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name != "Ahmad Fauzi" || got.Phone != "08123456789" || got.Email != "ahmad@example.com" || got.Role != "Registrasi" {
		t.Fatalf("fields not normalized: %+v", got)
	}
	if got.Status != models.VolunteerStatusActive {
		t.Fatalf("expected default active status, got %q", got.Status)
	}
	if got.Notes != "Siap pagi" {
		t.Fatalf("notes not trimmed: %q", got.Notes)
	}

	for _, tc := range []struct {
		name string
		in   models.VolunteerInput
	}{
		{"empty name", models.VolunteerInput{Name: "   ", Role: "Konsumsi"}},
		{"name too long", models.VolunteerInput{Name: strings.Repeat("a", maxVolunteerNameRunes+1), Role: "Konsumsi"}},
		{"phone too long", models.VolunteerInput{Name: "Budi", Phone: strings.Repeat("1", maxVolunteerPhoneRunes+1), Role: "Konsumsi"}},
		{"invalid email", models.VolunteerInput{Name: "Budi", Email: "bukan-email", Role: "Konsumsi"}},
		{"empty role", models.VolunteerInput{Name: "Budi", Role: "  "}},
		{"role too long", models.VolunteerInput{Name: "Budi", Role: strings.Repeat("r", maxVolunteerRoleRunes+1)}},
		{"invalid status", models.VolunteerInput{Name: "Budi", Role: "Konsumsi", Status: "pending"}},
		{"notes too long", models.VolunteerInput{Name: "Budi", Role: "Konsumsi", Notes: strings.Repeat("n", maxVolunteerNotesRunes+1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := validateVolunteerInput(tc.in); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestValidateVolunteerShiftInput(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	start := time.Date(2027, 2, 1, 7, 0, 0, 0, loc)
	end := time.Date(2027, 2, 1, 9, 0, 0, 0, loc)
	volID := uuid.New()
	nilSess := uuid.Nil

	got, err := validateVolunteerShiftInput(models.VolunteerShiftInput{
		VolunteerID: volID,
		SessionID:   &nilSess,
		Task:        "  Jaga meja registrasi  ",
		Location:    "  Gerbang Utama ",
		StartsAt:    start,
		EndsAt:      end,
		Notes:       "  Datang 15 menit lebih awal ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Task != "Jaga meja registrasi" || got.Location != "Gerbang Utama" || got.Notes != "Datang 15 menit lebih awal" {
		t.Fatalf("fields not trimmed: %+v", got)
	}
	if got.SessionID != nil {
		t.Fatalf("expected nil session id normalized to nil pointer, got %v", got.SessionID)
	}
	if got.StartsAt.Location() != time.UTC || got.EndsAt.Location() != time.UTC {
		t.Fatalf("expected UTC timestamps, got %v / %v", got.StartsAt.Location(), got.EndsAt.Location())
	}

	for _, tc := range []struct {
		name string
		in   models.VolunteerShiftInput
	}{
		{"nil volunteer", models.VolunteerShiftInput{Task: "Tugas", StartsAt: start, EndsAt: end}},
		{"empty task", models.VolunteerShiftInput{VolunteerID: volID, Task: "  ", StartsAt: start, EndsAt: end}},
		{"task too long", models.VolunteerShiftInput{VolunteerID: volID, Task: strings.Repeat("t", maxShiftTaskRunes+1), StartsAt: start, EndsAt: end}},
		{"location too long", models.VolunteerShiftInput{VolunteerID: volID, Task: "Tugas", Location: strings.Repeat("l", maxShiftLocRunes+1), StartsAt: start, EndsAt: end}},
		{"missing start", models.VolunteerShiftInput{VolunteerID: volID, Task: "Tugas", EndsAt: end}},
		{"missing end", models.VolunteerShiftInput{VolunteerID: volID, Task: "Tugas", StartsAt: start}},
		{"end equals start", models.VolunteerShiftInput{VolunteerID: volID, Task: "Tugas", StartsAt: start, EndsAt: start}},
		{"end before start", models.VolunteerShiftInput{VolunteerID: volID, Task: "Tugas", StartsAt: end, EndsAt: start}},
		{"notes too long", models.VolunteerShiftInput{VolunteerID: volID, Task: "Tugas", StartsAt: start, EndsAt: end, Notes: strings.Repeat("n", maxShiftNotesRunes+1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := validateVolunteerShiftInput(tc.in); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}
