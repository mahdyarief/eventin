package repositories

import (
	"testing"

	"eventin/internal/models"
)

func TestEffectiveMaxTicketsPerContact(t *testing.T) {
	for _, tc := range []struct {
		name  string
		allow bool
		max   int
		want  int
	}{
		{"disabled forces 1", false, 5, 1},
		{"enabled clamps low to 1", true, 0, 1},
		{"enabled clamps negative to 1", true, -3, 1},
		{"enabled keeps valid value", true, 4, 4},
		{"enabled clamps high to max", true, 99, models.MaxTicketsPerContact},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := effectiveMaxTicketsPerContact(tc.allow, tc.max); got != tc.want {
				t.Fatalf("effectiveMaxTicketsPerContact(%v, %d) = %d, want %d", tc.allow, tc.max, got, tc.want)
			}
		})
	}
}

func TestCheckContactQuota(t *testing.T) {
	for _, tc := range []struct {
		name      string
		allow     bool
		max       int
		existing  int
		requested int
		wantErr   bool
	}{
		{"single non-family allowed", false, 1, 0, 1, false},
		{"duplicate non-family rejected", false, 1, 1, 1, true},
		{"multi non-family rejected", false, 5, 0, 2, true},
		{"zero requested rejected", true, 5, 0, 0, true},
		{"family exact limit allowed", true, 4, 1, 3, false},
		{"family over limit rejected", true, 4, 2, 3, true},
		{"family already full rejected", true, 2, 2, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkContactQuota(tc.allow, tc.max, tc.existing, tc.requested)
			if (err != nil) != tc.wantErr {
				t.Fatalf("checkContactQuota() err = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}

func TestCheckEventQuota(t *testing.T) {
	for _, tc := range []struct {
		name       string
		capacity   int
		registered int
		requested  int
		wantErr    bool
	}{
		{"exact remaining allowed", 10, 7, 3, false},
		{"exceeding remaining rejected", 10, 8, 3, true},
		{"full event rejected", 10, 10, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkEventQuota(tc.capacity, tc.registered, tc.requested)
			if (err != nil) != tc.wantErr {
				t.Fatalf("checkEventQuota(%d, %d, %d) err = %v, wantErr = %v", tc.capacity, tc.registered, tc.requested, err, tc.wantErr)
			}
		})
	}
}

func TestExpandFamilyMembers(t *testing.T) {
	t.Run("member_items overrides area and falls back when empty", func(t *testing.T) {
		req := models.FamilyRegistration{
			Area: models.AreaIkhwan,
			MemberItems: []models.FamilyMemberInput{
				{Name: "Ayah"},
				{Name: "Ibu", Area: models.AreaAkhwat},
			},
		}
		items, areas := expandFamilyMembers(req)
		if len(items) != 2 || len(areas) != 2 {
			t.Fatalf("unexpected lengths: items=%d areas=%d", len(items), len(areas))
		}
		if areas[0] != models.AreaIkhwan || areas[1] != models.AreaAkhwat {
			t.Fatalf("got areas %v, want [ikhwan akhwat]", areas)
		}
	})

	t.Run("backward compatible members uses shared area", func(t *testing.T) {
		req := models.FamilyRegistration{
			Members: []string{"Ayah", "Putra"},
			Area:    models.AreaIkhwan,
		}
		items, areas := expandFamilyMembers(req)
		if len(items) != 2 || areas[0] != models.AreaIkhwan || areas[1] != models.AreaIkhwan {
			t.Fatalf("unexpected expanded result: items=%+v areas=%v", items, areas)
		}
	})
}
