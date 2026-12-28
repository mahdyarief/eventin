package handlers

import (
	"strings"
	"testing"

	"eventin/internal/models"
)

func TestNormalizeFamilySettings(t *testing.T) {
	t.Run("disabled resets max to 1", func(t *testing.T) {
		ev := validEventForTest()
		ev.AllowFamilyRegistration = false
		ev.MaxTicketsPerContact = 8
		if err := normalizeFamilySettings(&ev); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ev.MaxTicketsPerContact != 1 {
			t.Fatalf("MaxTicketsPerContact = %d, want 1", ev.MaxTicketsPerContact)
		}
	})

	t.Run("enabled rejects out of range", func(t *testing.T) {
		for _, bad := range []int{0, -1, models.MaxTicketsPerContact + 1} {
			ev := validEventForTest()
			ev.AllowFamilyRegistration = true
			ev.MaxTicketsPerContact = bad
			if err := normalizeFamilySettings(&ev); err == nil {
				t.Fatalf("expected error for max=%d", bad)
			}
		}
	})

	t.Run("enabled keeps valid value", func(t *testing.T) {
		ev := validEventForTest()
		ev.AllowFamilyRegistration = true
		ev.MaxTicketsPerContact = 5
		if err := normalizeFamilySettings(&ev); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ev.MaxTicketsPerContact != 5 {
			t.Fatalf("MaxTicketsPerContact = %d, want 5", ev.MaxTicketsPerContact)
		}
	})
}

func TestValidateFamilyRegistration(t *testing.T) {
	t.Run("valid trims and normalizes", func(t *testing.T) {
		req := models.FamilyRegistration{
			Email:   "  Keluarga@Example.COM ",
			Phone:   " 08123456789 ",
			Members: []string{" Ayah ", " Ibu ", " Anak "},
		}
		if err := validateFamilyRegistration(&req); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if req.Email != "keluarga@example.com" || req.Phone != "08123456789" {
			t.Fatalf("unexpected normalized contact: %+v", req)
		}
		if strings.Join(req.Members, ",") != "Ayah,Ibu,Anak" {
			t.Fatalf("unexpected members: %v", req.Members)
		}
	})

	t.Run("rejects empty member list", func(t *testing.T) {
		req := models.FamilyRegistration{Email: "a@example.com"}
		if err := validateFamilyRegistration(&req); err == nil {
			t.Fatal("expected error for empty members")
		}
	})

	t.Run("rejects blank member name", func(t *testing.T) {
		req := models.FamilyRegistration{Email: "a@example.com", Members: []string{"Ayah", "   "}}
		if err := validateFamilyRegistration(&req); err == nil {
			t.Fatal("expected error for blank member name")
		}
	})

	t.Run("rejects oversized member list", func(t *testing.T) {
		members := make([]string, models.MaxTicketsPerContact+1)
		for i := range members {
			members[i] = "Anggota"
		}
		req := models.FamilyRegistration{Email: "a@example.com", Members: members}
		if err := validateFamilyRegistration(&req); err == nil {
			t.Fatal("expected error for too many members")
		}
	})

	t.Run("valid member_items trims areas and syncs names", func(t *testing.T) {
		req := models.FamilyRegistration{
			Email: "a@example.com",
			MemberItems: []models.FamilyMemberInput{
				{Name: " Ayah ", Area: " Ikhwan "},
				{Name: " Ibu ", Area: "AKHWAT"},
			},
		}
		if err := validateFamilyRegistration(&req); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if strings.Join(req.Members, ",") != "Ayah,Ibu" {
			t.Fatalf("expected synced members [Ayah Ibu], got %v", req.Members)
		}
		if req.MemberItems[0].Area != models.AreaIkhwan || req.MemberItems[1].Area != models.AreaAkhwat {
			t.Fatalf("unexpected normalized member_items: %+v", req.MemberItems)
		}
	})

	t.Run("rejects invalid area in member_items", func(t *testing.T) {
		req := models.FamilyRegistration{
			Email: "a@example.com",
			MemberItems: []models.FamilyMemberInput{
				{Name: "Ayah", Area: "umum"},
			},
		}
		if err := validateFamilyRegistration(&req); err == nil {
			t.Fatal("expected error for invalid member area")
		}
	})
}
