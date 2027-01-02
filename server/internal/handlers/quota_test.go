package handlers

import (
	"math"
	"strings"
	"testing"
	"time"

	"eventin/internal/models"
)

func intPtr(v int) *int { return &v }

func TestNormalizeAreaQuotaSettings(t *testing.T) {
	e := models.Event{
		EnableAreaQuota: false,
		IkhwanCapacity:  intPtr(10),
		AkhwatCapacity:  intPtr(10),
		IkhwanGate:      "Pintu A",
		AkhwatGate:      "Pintu B",
	}
	if err := normalizeAreaQuotaSettings(&e); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if e.IkhwanCapacity != nil || e.AkhwatCapacity != nil || e.IkhwanGate != "" || e.AkhwatGate != "" {
		t.Fatalf("expected area quota fields cleared when disabled, got %+v", e)
	}

	enabled := models.Event{
		EnableAreaQuota: true,
		IkhwanCapacity:  intPtr(-1),
	}
	if err := normalizeAreaQuotaSettings(&enabled); err == nil {
		t.Fatal("expected error for negative ikhwan capacity")
	}

	for _, tooBig := range []models.Event{
		{EnableAreaQuota: true, IkhwanCapacity: intPtr(math.MaxInt32 + 1)},
		{EnableAreaQuota: true, AkhwatCapacity: intPtr(math.MaxInt32 + 1)},
	} {
		if err := normalizeAreaQuotaSettings(&tooBig); err == nil {
			t.Errorf("expected error for an area capacity above int32: %+v", tooBig)
		}
	}

	longGate := models.Event{
		EnableAreaQuota: true,
		AkhwatGate:      strings.Repeat("a", 151),
	}
	if err := normalizeAreaQuotaSettings(&longGate); err == nil {
		t.Fatal("expected error for gate exceeding 150 chars")
	}

	valid := models.Event{
		EnableAreaQuota: true,
		IkhwanCapacity:  intPtr(50),
		AkhwatCapacity:  intPtr(60),
		IkhwanGate:      "  Gerbang Utara  ",
		AkhwatGate:      "  Gerbang Selatan  ",
	}
	if err := normalizeAreaQuotaSettings(&valid); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if valid.IkhwanGate != "Gerbang Utara" || valid.AkhwatGate != "Gerbang Selatan" {
		t.Fatalf("expected trimmed gates, got %q / %q", valid.IkhwanGate, valid.AkhwatGate)
	}
}

func TestValidateSessionInputQuotaAndGate(t *testing.T) {
	now := time.Now().UTC()
	_, err := validateSessionInput(sessionInput{
		Title:    "Sesi Pagi",
		StartsAt: now,
		EndsAt:   now.Add(time.Hour),
		Capacity: intPtr(0),
	}, 0, "Sesi 1")
	if err == nil {
		t.Fatal("expected error for capacity < 1")
	}

	_, err = validateSessionInput(sessionInput{
		Title:    "Sesi Pagi",
		StartsAt: now,
		EndsAt:   now.Add(time.Hour),
		Gate:     strings.Repeat("g", 151),
	}, 0, "Sesi 1")
	if err == nil {
		t.Fatal("expected error for gate > 150 chars")
	}

	got, err := validateSessionInput(sessionInput{
		Title:    "Sesi Pagi",
		StartsAt: now,
		EndsAt:   now.Add(time.Hour),
		Gate:     "  Pintu Timur  ",
		Capacity: intPtr(40),
	}, 0, "Sesi 1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Gate != "Pintu Timur" || got.Capacity == nil || *got.Capacity != 40 {
		t.Fatalf("unexpected validated session: %+v", got)
	}
}
