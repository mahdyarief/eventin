package repositories

import (
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestEvaluateMealEligibility(t *testing.T) {
	eventID := uuid.New()
	otherEventID := uuid.New()
	now := time.Now().UTC()

	base := ticketCheckInMeta{
		TicketID:       uuid.New(),
		RegistrationID: uuid.New(),
		EventID:        eventID,
		EventStatus:    models.EventStatusPublished,
		ApprovalStatus: models.ApprovalStatusApproved,
		HasTicket:      true,
	}

	tests := []struct {
		name    string
		meta    ticketCheckInMeta
		wantErr bool
	}{
		{
			name: "active published ticket is eligible",
			meta: base,
		},
		{
			name: "active closed event ticket is eligible",
			meta: func() ticketCheckInMeta {
				m := base
				m.EventStatus = models.EventStatusClosed
				return m
			}(),
		},
		{
			name: "wrong event rejected",
			meta: func() ticketCheckInMeta {
				m := base
				m.EventID = otherEventID
				return m
			}(),
			wantErr: true,
		},
		{
			name: "draft event rejected",
			meta: func() ticketCheckInMeta {
				m := base
				m.EventStatus = models.EventStatusDraft
				return m
			}(),
			wantErr: true,
		},
		{
			name: "pending approval rejected",
			meta: func() ticketCheckInMeta {
				m := base
				m.ApprovalStatus = models.ApprovalStatusPending
				return m
			}(),
			wantErr: true,
		},
		{
			name: "cancelled registration rejected",
			meta: func() ticketCheckInMeta {
				m := base
				m.CancelledAt = sql.NullTime{Time: now, Valid: true}
				return m
			}(),
			wantErr: true,
		},
		{
			name: "missing ticket rejected",
			meta: func() ticketCheckInMeta {
				m := base
				m.HasTicket = false
				return m
			}(),
			wantErr: true,
		},
		{
			name: "revoked ticket rejected",
			meta: func() ticketCheckInMeta {
				m := base
				m.RevokedAt = sql.NullTime{Time: now, Valid: true}
				return m
			}(),
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := evaluateMealEligibility(eventID, tc.meta)
			if (err != nil) != tc.wantErr {
				t.Fatalf("evaluateMealEligibility() err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestBuildMealRedemptionSummary(t *testing.T) {
	eventID := uuid.New()
	now := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)
	cancelledAt := now.Add(-time.Hour)

	regA := uuid.New()
	regB := uuid.New()
	regC := uuid.New()
	regDeclined := uuid.New()
	regCancelled := uuid.New()
	regPending := uuid.New()

	cfg := consumptionConfig{
		Enabled:           true,
		PortionsPerPerson: 1,
		FieldKey:          "perlu_konsumsi",
	}

	rows := []mealSummaryRow{
		{RegistrationID: regA, ApprovalStatus: models.ApprovalStatusApproved, Answers: map[string]any{"perlu_konsumsi": true}},
		{RegistrationID: regB, ApprovalStatus: models.ApprovalStatusApproved, Answers: map[string]any{"perlu_konsumsi": float64(2)}},
		{RegistrationID: regC, ApprovalStatus: models.ApprovalStatusApproved, Answers: map[string]any{"perlu_konsumsi": true}},
		{RegistrationID: regDeclined, ApprovalStatus: models.ApprovalStatusApproved, Answers: map[string]any{"perlu_konsumsi": false}},
		{RegistrationID: regCancelled, ApprovalStatus: models.ApprovalStatusApproved, CancelledAt: &cancelledAt, Answers: map[string]any{"perlu_konsumsi": true}},
		{RegistrationID: regPending, ApprovalStatus: models.ApprovalStatusPending, Answers: map[string]any{"perlu_konsumsi": true}},
	}
	redeemed := map[uuid.UUID]int{
		regA: 1,
		regB: 2,
	}

	got := buildMealRedemptionSummary(eventID, cfg, rows, redeemed, now)

	if !got.Enabled {
		t.Fatal("expected Enabled = true")
	}
	if got.TotalEntitledRecipients != 3 || got.TotalEntitledPortions != 4 {
		t.Fatalf("entitled = (%d, %d), want (3, 4)", got.TotalEntitledRecipients, got.TotalEntitledPortions)
	}
	if got.RedeemedRecipients != 2 || got.RedeemedPortions != 3 {
		t.Fatalf("redeemed = (%d, %d), want (2, 3)", got.RedeemedRecipients, got.RedeemedPortions)
	}
	if got.RemainingRecipients != 1 || got.RemainingPortions != 1 {
		t.Fatalf("remaining = (%d, %d), want (1, 1)", got.RemainingRecipients, got.RemainingPortions)
	}
}
