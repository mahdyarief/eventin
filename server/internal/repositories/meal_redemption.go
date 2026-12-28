package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type mealSummaryRow struct {
	RegistrationID uuid.UUID
	ApprovalStatus string
	CancelledAt    *time.Time
	Answers        map[string]any
}

func evaluateMealEligibility(expectedEventID uuid.UUID, t ticketCheckInMeta) error {
	if t.EventID != expectedEventID {
		return apperr.New(apperr.KindNotFound, "Tiket terdaftar untuk acara lain.")
	}
	if t.EventStatus != models.EventStatusPublished && t.EventStatus != models.EventStatusClosed {
		return apperr.New(apperr.KindForbidden, "Acara tidak aktif untuk penukaran konsumsi.")
	}
	if t.ApprovalStatus != models.ApprovalStatusApproved {
		return apperr.New(apperr.KindForbidden, "Tiket belum disetujui atau ditolak.")
	}
	if t.CancelledAt.Valid {
		return apperr.New(apperr.KindForbidden, "Pendaftaran telah dibatalkan.")
	}
	if !t.HasTicket {
		return apperr.New(apperr.KindForbidden, "Tiket belum diterbitkan.")
	}
	if t.RevokedAt.Valid {
		return apperr.New(apperr.KindNotFound, "Tiket sudah dicabut.")
	}
	return nil
}

func buildMealRedemptionSummary(
	eventID uuid.UUID,
	cfg consumptionConfig,
	rows []mealSummaryRow,
	redeemedPortions map[uuid.UUID]int,
	generatedAt time.Time,
) models.MealRedemptionSummary {
	summary := models.MealRedemptionSummary{
		EventID:     eventID,
		Enabled:     cfg.Enabled,
		GeneratedAt: generatedAt.UTC(),
	}
	for _, row := range rows {
		if row.CancelledAt != nil || row.ApprovalStatus != models.ApprovalStatusApproved {
			continue
		}
		portions := resolveConsumptionPortions(cfg, row.Answers)
		if portions > 0 {
			summary.TotalEntitledRecipients++
			summary.TotalEntitledPortions += portions
		}
		taken, isRedeemed := redeemedPortions[row.RegistrationID]
		if !isRedeemed {
			continue
		}
		summary.RedeemedRecipients++
		summary.RedeemedPortions += taken
	}
	summary.RemainingRecipients = max(summary.TotalEntitledRecipients-summary.RedeemedRecipients, 0)
	summary.RemainingPortions = max(summary.TotalEntitledPortions-summary.RedeemedPortions, 0)
	return summary
}

func (r *EventRepository) loadEventConsumptionConfigTx(ctx context.Context, tx *sql.Tx, eventID uuid.UUID) (consumptionConfig, error) {
	var cfg consumptionConfig
	err := tx.QueryRowContext(ctx, `
		SELECT consumption_enabled, consumption_portions_per_person, consumption_field_key, consumption_note
		FROM events
		WHERE id = $1
	`, eventID).Scan(&cfg.Enabled, &cfg.PortionsPerPerson, &cfg.FieldKey, &cfg.Note)
	if err != nil {
		return cfg, translateNotFound("events", err)
	}
	return cfg, nil
}

func (r *EventRepository) loadRegistrationMealContextTx(ctx context.Context, tx *sql.Tx, registrationID uuid.UUID) (string, map[string]any, error) {
	var area string
	var rawAnswers []byte
	err := tx.QueryRowContext(ctx, `
		SELECT area, COALESCE(answers, '{}'::jsonb)
		FROM registrations
		WHERE id = $1
	`, registrationID).Scan(&area, &rawAnswers)
	if err != nil {
		return "", nil, err
	}
	answers := map[string]any{}
	if len(rawAnswers) > 0 {
		_ = json.Unmarshal(rawAnswers, &answers)
	}
	return area, answers, nil
}

func (r *EventRepository) loadExistingMealRedemptionTx(ctx context.Context, tx *sql.Tx, registrationID uuid.UUID) (models.MealRedemptionResult, error) {
	var existing models.MealRedemptionResult
	err := tx.QueryRowContext(ctx, `
		SELECT m.id, m.portions, m.method, m.redeemed_at, coalesce(a.email, '')
		FROM meal_redemptions m
		LEFT JOIN authula.users a ON a.id = m.redeemed_by
		WHERE m.registration_id = $1
	`, registrationID).Scan(
		&existing.RedemptionID,
		&existing.Portions,
		&existing.Method,
		&existing.RedeemedAt,
		&existing.RedeemedByEmail,
	)
	return existing, err
}

// RedeemMeal records a participant's meal redemption inside an atomic transaction.
// It enforces one redemption per registration via a unique constraint and never modifies check-ins.
func (r *EventRepository) RedeemMeal(ctx context.Context, s Scan, note string) (models.MealRedemptionResult, error) {
	var result models.MealRedemptionResult
	method := scanMethod(s)
	note = strings.TrimSpace(note)

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	if _, err = loadStaffAccessTx(ctx, tx, s.EventID, s.UserID, s.GlobalRole); err != nil {
		return result, err
	}
	cfg, err := r.loadEventConsumptionConfigTx(ctx, tx, s.EventID)
	if err != nil {
		return result, err
	}
	if !cfg.Enabled {
		return result, apperr.New(apperr.KindConflict, "Penukaran konsumsi belum diaktifkan untuk acara ini.")
	}

	meta, found, err := lookupTicketMetaTx(ctx, tx, s)
	if err != nil {
		return result, err
	}
	if !found {
		return result, apperr.New(apperr.KindNotFound, "Tiket tidak valid untuk acara ini.")
	}
	if err = evaluateMealEligibility(s.EventID, meta); err != nil {
		return result, err
	}

	area, answers, err := r.loadRegistrationMealContextTx(ctx, tx, meta.RegistrationID)
	if err != nil {
		return result, err
	}
	portions := resolveConsumptionPortions(cfg, answers)
	if portions <= 0 {
		return result, apperr.New(apperr.KindConflict, "Peserta ini tidak memiliki jatah konsumsi.")
	}

	result.RegistrationID = meta.RegistrationID
	result.Name = meta.Name
	result.Area = area
	result.SessionTitle = meta.SessionTitle
	result.Method = method
	result.Portions = portions

	insertErr := tx.QueryRowContext(ctx, `
		INSERT INTO meal_redemptions (
			event_id, registration_id, ticket_id, redeemed_by, portions, method, note
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (registration_id) DO NOTHING
		RETURNING id, redeemed_at
	`, s.EventID, meta.RegistrationID, meta.TicketID, s.UserID, portions, method, note).Scan(
		&result.RedemptionID,
		&result.RedeemedAt,
	)

	if errors.Is(insertErr, sql.ErrNoRows) {
		existing, fetchErr := r.loadExistingMealRedemptionTx(ctx, tx, meta.RegistrationID)
		if fetchErr != nil {
			return result, fetchErr
		}
		result.Result = models.MealRedemptionStatusAlreadyRedeemed
		result.RedemptionID = existing.RedemptionID
		result.Portions = existing.Portions
		result.Method = existing.Method
		result.RedeemedAt = existing.RedeemedAt
		result.RedeemedByEmail = existing.RedeemedByEmail
		result.Message = "Jatah konsumsi sudah ditukar sebelumnya."
		return result, tx.Commit()
	}
	if insertErr != nil {
		return result, insertErr
	}

	_ = tx.QueryRowContext(ctx, `SELECT coalesce(email, '') FROM authula.users WHERE id = $1`, s.UserID).Scan(&result.RedeemedByEmail)
	result.Result = models.MealRedemptionStatusRedeemed
	result.Message = "Penukaran konsumsi tercatat."
	return result, tx.Commit()
}

func (r *EventRepository) ListMealRedemptions(ctx context.Context, e models.Event, limit, offset int) (models.MealRedemptionList, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	if offset < 0 {
		offset = 0
	}
	out := models.MealRedemptionList{
		Items:  []models.MealRedemptionItem{},
		Limit:  limit,
		Offset: offset,
	}

	summaryRows, err := r.queryMealSummaryRows(ctx, e.ID)
	if err != nil {
		return out, err
	}
	redeemedByReg, err := r.queryRedeemedPortionsMap(ctx, e.ID)
	if err != nil {
		return out, err
	}
	cfg := consumptionConfig{
		Enabled:           e.ConsumptionEnabled,
		PortionsPerPerson: e.ConsumptionPortionsPerPerson,
		FieldKey:          e.ConsumptionFieldKey,
		Note:              e.ConsumptionNote,
	}
	out.Summary = buildMealRedemptionSummary(e.ID, cfg, summaryRows, redeemedByReg, time.Now())
	out.Total = len(redeemedByReg)

	rows, err := r.queryContext(ctx, `
		SELECT
			m.id, m.event_id, m.registration_id, m.ticket_id,
			r.name, r.area, coalesce(s.title, ''),
			m.portions, m.method, m.redeemed_by, coalesce(a.email, ''),
			m.redeemed_at, m.note
		FROM meal_redemptions m
		JOIN registrations r ON r.id = m.registration_id
		LEFT JOIN event_sessions s ON s.id = r.session_id
		LEFT JOIN authula.users a ON a.id = m.redeemed_by
		WHERE m.event_id = $1
		ORDER BY m.redeemed_at DESC, m.id DESC
		LIMIT $2 OFFSET $3
	`, e.ID, limit, offset)
	if err != nil {
		return out, err
	}
	items, err := collectRows(rows, func(row rowScanner) (models.MealRedemptionItem, error) {
		var item models.MealRedemptionItem
		err := row.Scan(
			&item.ID, &item.EventID, &item.RegistrationID, &item.TicketID,
			&item.AttendeeName, &item.Area, &item.SessionTitle,
			&item.Portions, &item.Method, &item.RedeemedBy, &item.RedeemedByEmail,
			&item.RedeemedAt, &item.Note,
		)
		return item, err
	})
	if err != nil {
		return out, err
	}
	out.Items = items
	return out, nil
}

func (r *EventRepository) queryMealSummaryRows(ctx context.Context, eventID uuid.UUID) ([]mealSummaryRow, error) {
	rows, err := r.queryContext(ctx, `
		SELECT id, approval_status, cancelled_at, COALESCE(answers, '{}'::jsonb)
		FROM registrations
		WHERE event_id = $1
	`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (mealSummaryRow, error) {
		var item mealSummaryRow
		var rawAnswers []byte
		if err := row.Scan(&item.RegistrationID, &item.ApprovalStatus, &item.CancelledAt, &rawAnswers); err != nil {
			return item, err
		}
		if len(rawAnswers) > 0 {
			_ = json.Unmarshal(rawAnswers, &item.Answers)
		}
		return item, nil
	})
}

func (r *EventRepository) queryRedeemedPortionsMap(ctx context.Context, eventID uuid.UUID) (map[uuid.UUID]int, error) {
	rows, err := r.queryContext(ctx, `
		SELECT registration_id, portions
		FROM meal_redemptions
		WHERE event_id = $1
	`, eventID)
	if err != nil {
		return nil, err
	}
	result := make(map[uuid.UUID]int)
	items, err := collectRows(rows, func(row rowScanner) (struct {
		id       uuid.UUID
		portions int
	}, error) {
		var entry struct {
			id       uuid.UUID
			portions int
		}
		err := row.Scan(&entry.id, &entry.portions)
		return entry, err
	})
	if err != nil {
		return nil, err
	}
	for _, entry := range items {
		result[entry.id] = entry.portions
	}
	return result, nil
}
