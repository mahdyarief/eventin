package handlers

import (
	"testing"

	"eventin/internal/models"
	"eventin/internal/repositories"
)

func TestValidateInviteCreate(t *testing.T) {
	req := models.InviteCreateRequest{Label: "  VIP Tamu  ", Code: "vip-2026", MaxUses: 5}
	if err := validateInviteCreate(&req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Label != "VIP Tamu" || req.Code != "VIP-2026" {
		t.Fatalf("unexpected normalized invite: %+v", req)
	}

	auto := models.InviteCreateRequest{}
	if err := validateInviteCreate(&auto); err != nil {
		t.Fatalf("unexpected error for auto code: %v", err)
	}
	if auto.MaxUses != 1 || len(auto.Code) < 4 {
		t.Fatalf("unexpected defaults: %+v", auto)
	}

	bad := []models.InviteCreateRequest{
		{Code: "AB"},
		{Code: "BAD CODE!"},
		{Code: "VALID", MaxUses: -1},
		{Code: "VALID", MaxUses: models.MaxInviteMaxUses + 1},
	}
	for _, tc := range bad {
		if err := validateInviteCreate(&tc); err == nil {
			t.Fatalf("expected error for %+v", tc)
		}
	}
}

func TestNormalizeAttendeeStatusApprovalFilters(t *testing.T) {
	got, err := normalizeAttendeeStatus("pending")
	if err != nil || got != repositories.AttendeeStatusPending {
		t.Fatalf("pending = %q, %v", got, err)
	}
	got, err = normalizeAttendeeStatus("rejected")
	if err != nil || got != repositories.AttendeeStatusRejected {
		t.Fatalf("rejected = %q, %v", got, err)
	}
	if _, err := normalizeAttendeeStatus("unknown"); err == nil {
		t.Fatal("expected error for unknown status")
	}
}
