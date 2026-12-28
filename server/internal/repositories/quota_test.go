package repositories

import (
	"testing"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func intPtr(v int) *int { return &v }

func TestNormalizeArea(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "empty", input: "   ", want: ""},
		{name: "ikhwan uppercase", input: " Ikhwan ", want: models.AreaIkhwan},
		{name: "akhwat lowercase", input: "akhwat", want: models.AreaAkhwat},
		{name: "invalid", input: "umum", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeArea(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got nil", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestResolveTicketGate(t *testing.T) {
	if got := resolveTicketGate("Gerbang Utama", "Gerbang Sesi", models.AreaIkhwan, "Pintu A (Ikhwan)", "Pintu B (Akhwat)"); got != "Pintu A (Ikhwan)" {
		t.Fatalf("area gate should win, got %q", got)
	}
	if got := resolveTicketGate("Gerbang Utama", "Gerbang Sesi", models.AreaAkhwat, "Pintu A", ""); got != "Gerbang Sesi" {
		t.Fatalf("session gate should win when area gate empty, got %q", got)
	}
	if got := resolveTicketGate("Gerbang Utama", "", models.AreaIkhwan, "", ""); got != "Gerbang Utama" {
		t.Fatalf("event gate should be fallback, got %q", got)
	}
}

func TestCheckAreaQuota(t *testing.T) {
	disabled := models.Event{EnableAreaQuota: false}
	if err := checkAreaQuota(disabled, "", 5); err != nil {
		t.Fatalf("disabled area quota should allow empty area, got %v", err)
	}

	e := models.Event{
		EnableAreaQuota:  true,
		IkhwanCapacity:   intPtr(10),
		IkhwanRegistered: 9,
		AkhwatCapacity:   intPtr(0),
		AkhwatRegistered: 0,
	}
	if err := checkAreaQuota(e, "", 1); err == nil {
		t.Fatal("expected error when area missing")
	} else if status, _ := apperr.From(err); status != 400 {
		t.Fatalf("expected 400, got %d", status)
	}
	if err := checkAreaQuota(e, models.AreaIkhwan, 1); err != nil {
		t.Fatalf("last ikhwan seat should be allowed, got %v", err)
	}
	if err := checkAreaQuota(e, models.AreaIkhwan, 2); err == nil {
		t.Fatal("expected conflict for 2 seats when 1 remains")
	} else if status, _ := apperr.From(err); status != 409 {
		t.Fatalf("expected 409, got %d", status)
	}
	if err := checkAreaQuota(e, models.AreaAkhwat, 1); err == nil {
		t.Fatal("expected conflict when akhwat capacity is 0")
	}
}

func TestCheckSessionQuota(t *testing.T) {
	unlimited := &models.EventSession{Title: "Sesi 1", Capacity: nil}
	if err := checkSessionQuota(unlimited, 500, 3); err != nil {
		t.Fatalf("nil capacity should be unlimited, got %v", err)
	}

	limited := &models.EventSession{Title: "Subuh", Capacity: intPtr(5)}
	if err := checkSessionQuota(limited, 3, 2); err != nil {
		t.Fatalf("exact remaining should be allowed, got %v", err)
	}
	if err := checkSessionQuota(limited, 4, 2); err == nil {
		t.Fatal("expected conflict when requested exceeds remaining")
	} else if status, _ := apperr.From(err); status != 409 {
		t.Fatalf("expected 409, got %d", status)
	}
}

func TestWithReservedAreaOffer(t *testing.T) {
	base := models.Event{
		EnableAreaQuota:  true,
		IkhwanCapacity:   intPtr(5),
		IkhwanRegistered: 3,
		AkhwatCapacity:   intPtr(5),
		AkhwatRegistered: 4,
	}

	reserved := withReservedAreaOffer(base, models.AreaIkhwan, 2)
	if reserved.IkhwanRegistered != 5 || reserved.AkhwatRegistered != 4 {
		t.Fatalf("unexpected reserved counts: %+v", reserved)
	}
	if err := checkAreaQuota(reserved, models.AreaIkhwan, 1); err == nil {
		t.Fatal("expected conflict when ikhwan active waitlist offers fill quota")
	} else if status, _ := apperr.From(err); status != 409 {
		t.Fatalf("expected 409, got %d", status)
	}

	unchanged := withReservedAreaOffer(base, models.AreaAkhwat, 0)
	if unchanged.AkhwatRegistered != 4 {
		t.Fatalf("zero offers must not change count: %+v", unchanged)
	}
	reservedAkhwat := withReservedAreaOffer(base, models.AreaAkhwat, 1)
	if err := checkAreaQuota(reservedAkhwat, models.AreaAkhwat, 1); err == nil {
		t.Fatal("expected conflict when akhwat active waitlist offer fills quota")
	}
}

func TestResolveAreaCounts(t *testing.T) {
	t.Run("mixed ikhwan and akhwat counts 1 each and resolves different gates", func(t *testing.T) {
		areas, counts, err := resolveAreaCounts(true, []string{" Ikhwan ", "akhwat"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if counts[models.AreaIkhwan] != 1 || counts[models.AreaAkhwat] != 1 {
			t.Fatalf("unexpected counts: %+v", counts)
		}
		gateIkhwan := resolveTicketGate("Gerbang Utama", "", areas[0], "Pintu A (Ikhwan)", "Pintu B (Akhwat)")
		gateAkhwat := resolveTicketGate("Gerbang Utama", "", areas[1], "Pintu A (Ikhwan)", "Pintu B (Akhwat)")
		if gateIkhwan != "Pintu A (Ikhwan)" || gateAkhwat != "Pintu B (Akhwat)" {
			t.Fatalf("unexpected gates: %q, %q", gateIkhwan, gateAkhwat)
		}

		e := models.Event{
			EnableAreaQuota:  true,
			IkhwanCapacity:   intPtr(2),
			IkhwanRegistered: 1,
			AkhwatCapacity:   intPtr(2),
			AkhwatRegistered: 1,
		}
		if err := checkAreaQuota(e, models.AreaIkhwan, counts[models.AreaIkhwan]); err != nil {
			t.Fatalf("expected ikhwan quota to fit: %v", err)
		}
		if err := checkAreaQuota(e, models.AreaAkhwat, counts[models.AreaAkhwat]); err != nil {
			t.Fatalf("expected akhwat quota to fit: %v", err)
		}

		eFullAkhwat := e
		eFullAkhwat.AkhwatRegistered = 2
		if err := checkAreaQuota(eFullAkhwat, models.AreaAkhwat, counts[models.AreaAkhwat]); err == nil {
			t.Fatal("expected conflict when akhwat area is full")
		} else if status, _ := apperr.From(err); status != 409 {
			t.Fatalf("expected 409, got %d", status)
		}
	})

	t.Run("missing area rejected when area quota enabled", func(t *testing.T) {
		if _, _, err := resolveAreaCounts(true, []string{"ikhwan", ""}); err == nil {
			t.Fatal("expected error for missing member area")
		} else if status, _ := apperr.From(err); status != 400 {
			t.Fatalf("expected 400, got %d", status)
		}
	})

	t.Run("area cleared when quota disabled", func(t *testing.T) {
		areas, counts, err := resolveAreaCounts(false, []string{"ikhwan", ""})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if areas[0] != "" || areas[1] != "" || counts[""] != 2 {
			t.Fatalf("expected empty areas count 2, got areas=%v counts=%v", areas, counts)
		}
	})
}
