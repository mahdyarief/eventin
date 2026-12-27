package repositories

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestResolveConsumptionPortions(t *testing.T) {
	tests := []struct {
		name    string
		cfg     consumptionConfig
		answers map[string]any
		want    int
	}{
		{
			name: "disabled returns zero",
			cfg:  consumptionConfig{Enabled: false, PortionsPerPerson: 2},
			want: 0,
		},
		{
			name: "default one portion per person",
			cfg:  consumptionConfig{Enabled: true, PortionsPerPerson: 0},
			want: 1,
		},
		{
			name: "custom portions per person without field key",
			cfg:  consumptionConfig{Enabled: true, PortionsPerPerson: 2},
			want: 2,
		},
		{
			name:    "boolean true uses base portions",
			cfg:     consumptionConfig{Enabled: true, PortionsPerPerson: 2, FieldKey: "perlu_konsumsi"},
			answers: map[string]any{"perlu_konsumsi": true},
			want:    2,
		},
		{
			name:    "boolean false returns zero",
			cfg:     consumptionConfig{Enabled: true, PortionsPerPerson: 2, FieldKey: "perlu_konsumsi"},
			answers: map[string]any{"perlu_konsumsi": false},
			want:    0,
		},
		{
			name:    "yesno string ya uses base portions",
			cfg:     consumptionConfig{Enabled: true, PortionsPerPerson: 3, FieldKey: "perlu_konsumsi"},
			answers: map[string]any{"perlu_konsumsi": "Ya"},
			want:    3,
		},
		{
			name:    "yesno string tidak returns zero",
			cfg:     consumptionConfig{Enabled: true, PortionsPerPerson: 3, FieldKey: "perlu_konsumsi"},
			answers: map[string]any{"perlu_konsumsi": "tidak"},
			want:    0,
		},
		{
			name:    "numeric json float64 returns explicit count",
			cfg:     consumptionConfig{Enabled: true, PortionsPerPerson: 1, FieldKey: "jumlah_porsi"},
			answers: map[string]any{"jumlah_porsi": float64(4)},
			want:    4,
		},
		{
			name:    "numeric string returns explicit count",
			cfg:     consumptionConfig{Enabled: true, PortionsPerPerson: 1, FieldKey: "jumlah_porsi"},
			answers: map[string]any{"jumlah_porsi": "2"},
			want:    2,
		},
		{
			name:    "numeric count capped at max",
			cfg:     consumptionConfig{Enabled: true, PortionsPerPerson: 1, FieldKey: "jumlah_porsi"},
			answers: map[string]any{"jumlah_porsi": float64(99)},
			want:    models.MaxConsumptionPortions,
		},
		{
			name:    "missing field key answer returns zero",
			cfg:     consumptionConfig{Enabled: true, PortionsPerPerson: 1, FieldKey: "perlu_konsumsi"},
			answers: map[string]any{"other": true},
			want:    0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveConsumptionPortions(tc.cfg, tc.answers)
			if got != tc.want {
				t.Fatalf("resolveConsumptionPortions() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestBuildConsumptionSummaryWithFamilyAndCancellation(t *testing.T) {
	eventID := uuid.New()
	sesA := uuid.New()
	sesB := uuid.New()
	cancelledAt := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

	cfg := consumptionConfig{
		Enabled:           true,
		PortionsPerPerson: 1,
		FieldKey:          "perlu_konsumsi",
		Note:              "Nasi box + air mineral",
	}
	sessions := []consumptionSessionInfo{
		{ID: sesA, Title: "Sesi Pagi"},
		{ID: sesB, Title: "Sesi Siang"},
	}
	rows := []consumptionRow{
		{
			SessionID:      &sesA,
			Area:           models.AreaIkhwan,
			ApprovalStatus: "approved",
			Answers:        map[string]any{"perlu_konsumsi": true},
		},
		// Family member 1 (active, wants consumption)
		{
			SessionID:      &sesA,
			Area:           models.AreaAkhwat,
			ApprovalStatus: "approved",
			IsFamily:       true,
			Answers:        map[string]any{"perlu_konsumsi": "ya"},
		},
		// Family member 2 (active, declined consumption)
		{
			SessionID:      &sesA,
			Area:           models.AreaAkhwat,
			ApprovalStatus: "approved",
			IsFamily:       true,
			Answers:        map[string]any{"perlu_konsumsi": false},
		},
		// Family member 3 (cancelled, previously wanted consumption)
		{
			SessionID:      &sesA,
			Area:           models.AreaAkhwat,
			ApprovalStatus: "approved",
			CancelledAt:    &cancelledAt,
			IsFamily:       true,
			Answers:        map[string]any{"perlu_konsumsi": true},
		},
		// Pending registration should not count in active total
		{
			SessionID:      &sesB,
			Area:           models.AreaIkhwan,
			ApprovalStatus: "pending",
			Answers:        map[string]any{"perlu_konsumsi": true},
		},
		// Unassigned session, active, numeric 2 portions
		{
			SessionID:      nil,
			Area:           "",
			ApprovalStatus: "approved",
			Answers:        map[string]any{"perlu_konsumsi": float64(2)},
		},
	}

	got := buildConsumptionSummary(eventID, cfg, rows, sessions, now)

	if got.Source != models.ConsumptionSourceFormField {
		t.Fatalf("source = %q, want %q", got.Source, models.ConsumptionSourceFormField)
	}
	if got.ActiveRegistrations != 4 {
		t.Fatalf("active_registrations = %d, want 4", got.ActiveRegistrations)
	}
	if got.FamilyRegistrations != 2 {
		t.Fatalf("family_registrations = %d, want 2", got.FamilyRegistrations)
	}
	if got.ActiveRecipients != 3 {
		t.Fatalf("active_recipients = %d, want 3", got.ActiveRecipients)
	}
	if got.TotalPortions != 4 {
		t.Fatalf("total_portions = %d, want 4", got.TotalPortions)
	}
	if got.CancelledRegistrations != 1 || got.CancelledRecipients != 1 || got.CancelledPortions != 1 {
		t.Fatalf("cancelled = (%d,%d,%d), want (1,1,1)", got.CancelledRegistrations, got.CancelledRecipients, got.CancelledPortions)
	}
	if got.PendingRegistrations != 1 {
		t.Fatalf("pending_registrations = %d, want 1", got.PendingRegistrations)
	}
	if len(got.BySession) != 3 {
		t.Fatalf("len(by_session) = %d, want 3 (Sesi Pagi, Sesi Siang, unassigned)", len(got.BySession))
	}
	if got.BySession[0].TotalPortions != 2 || got.BySession[0].CancelledPortions != 1 {
		t.Fatalf("sesi pagi = %+v, want total=2 cancelled=1", got.BySession[0])
	}
	if got.BySession[1].TotalPortions != 0 || got.BySession[1].ActiveRegistrations != 0 {
		t.Fatalf("sesi siang = %+v, want zeros", got.BySession[1])
	}
	if got.BySession[2].SessionID != nil || got.BySession[2].TotalPortions != 2 {
		t.Fatalf("unassigned session = %+v, want nil id & total=2", got.BySession[2])
	}
	if len(got.ByArea) != 3 {
		t.Fatalf("len(by_area) = %d, want 3", len(got.ByArea))
	}
	if got.ByArea[0].Area != models.AreaIkhwan || got.ByArea[0].TotalPortions != 1 {
		t.Fatalf("ikhwan = %+v", got.ByArea[0])
	}
	if got.ByArea[1].Area != models.AreaAkhwat || got.ByArea[1].TotalPortions != 1 || got.ByArea[1].CancelledPortions != 1 {
		t.Fatalf("akhwat = %+v", got.ByArea[1])
	}
	if got.ByArea[2].Area != "" || got.ByArea[2].TotalPortions != 2 {
		t.Fatalf("unassigned area = %+v", got.ByArea[2])
	}
}
