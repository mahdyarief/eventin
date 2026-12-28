package repositories

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type TicketCredential struct {
	Token string
	Code  string
}

func effectiveMaxTicketsPerContact(allowFamily bool, configured int) int {
	if !allowFamily {
		return models.MinTicketsPerContact
	}
	if configured < models.MinTicketsPerContact {
		return models.MinTicketsPerContact
	}
	if configured > models.MaxTicketsPerContact {
		return models.MaxTicketsPerContact
	}
	return configured
}

func checkContactQuota(allowFamily bool, configuredMax, existing, requested int) error {
	if requested < 1 {
		return apperr.New(apperr.KindBadRequest, "Minimal satu peserta wajib didaftarkan.")
	}
	if !allowFamily {
		if existing > 0 {
			return apperr.New(apperr.KindConflict, "Email sudah terdaftar. Gunakan pemulihan tiket.")
		}
		if requested > 1 {
			return apperr.New(apperr.KindConflict, "Pendaftaran keluarga tidak diaktifkan untuk acara ini.")
		}
		return nil
	}
	limit := effectiveMaxTicketsPerContact(true, configuredMax)
	if existing+requested > limit {
		remaining := limit - existing
		if remaining <= 0 {
			return apperr.New(apperr.KindConflict, "Batas maksimal %d tiket per kontak email sudah tercapai.", limit)
		}
		return apperr.New(apperr.KindConflict, "Kontak email ini hanya dapat menambah %d tiket lagi (maks. %d tiket).", remaining, limit)
	}
	return nil
}

func checkEventQuota(capacity, registered, requested int) error {
	remaining := models.ComputeSeatAvailability(capacity, registered, 0).Bookable
	if remaining <= 0 {
		return apperr.New(apperr.KindConflict, "Kuota acara sudah penuh.")
	}
	if requested > remaining {
		return apperr.New(apperr.KindConflict, "Sisa kuota hanya %d tempat.", remaining)
	}
	return nil
}

func expandFamilyMembers(req models.FamilyRegistration) ([]models.FamilyMemberInput, []string) {
	if len(req.MemberItems) > 0 {
		items := make([]models.FamilyMemberInput, len(req.MemberItems))
		areas := make([]string, len(req.MemberItems))
		for i, item := range req.MemberItems {
			area := item.Area
			if area == "" {
				area = req.Area
			}
			items[i] = models.FamilyMemberInput{Name: item.Name, Area: area}
			areas[i] = area
		}
		return items, areas
	}
	items := make([]models.FamilyMemberInput, len(req.Members))
	areas := make([]string, len(req.Members))
	for i, name := range req.Members {
		items[i] = models.FamilyMemberInput{Name: name, Area: req.Area}
		areas[i] = req.Area
	}
	return items, areas
}

// RegisterFamily registers multiple named family members under one contact email atomically.
// It locks the event row FOR UPDATE before reading counts so concurrent requests cannot oversell.
func (r *EventRepository) RegisterFamily(
	ctx context.Context,
	slug string,
	req models.FamilyRegistration,
	creds []TicketCredential,
) (uuid.UUID, models.Event, []models.TicketAssignment, error) {
	var e models.Event
	items, rawAreas := expandFamilyMembers(req)
	if len(items) == 0 || len(items) != len(creds) {
		return uuid.Nil, e, nil, apperr.New(apperr.KindBadRequest, "Data anggota keluarga tidak valid.")
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return uuid.Nil, e, nil, err
	}
	defer tx.Rollback()

	// Lock the event row first so quota and contact-limit reads see the committed state after lock wait.
	var open bool
	err = tx.QueryRowContext(ctx, `SELECT id,status='published' AND registration_opens_at<=clock_timestamp()
        AND registration_closes_at>clock_timestamp() FROM events WHERE slug=$1 FOR UPDATE`, slug).Scan(&e.ID, &open)
	if err != nil {
		return uuid.Nil, e, nil, translateNotFound("events", err)
	}
	if !open {
		return uuid.Nil, e, nil, apperr.New(apperr.KindConflict, "Pendaftaran belum dibuka atau sudah ditutup.")
	}

	e, err = scanEvent(tx.QueryRowContext(ctx, publicEvents+" AND e.id=$1", e.ID))
	if err != nil {
		return uuid.Nil, e, nil, err
	}
	if !e.AllowFamilyRegistration {
		return uuid.Nil, e, nil, apperr.New(apperr.KindConflict, "Pendaftaran keluarga tidak diaktifkan untuk acara ini.")
	}
	inviteID, err := consumeInviteTx(ctx, tx, e.ID, e.IsPrivate, req.InviteCode, req.InviteToken, len(items))
	if err != nil {
		return uuid.Nil, e, nil, err
	}
	if !e.RequireApproval {
		if err = checkEventQuota(e.Capacity, e.Registered+e.WaitlistOffered, len(items)); err != nil {
			return uuid.Nil, e, nil, err
		}
	}

	assignments, err := resolveFamilyAssignmentsTx(ctx, tx, e, req.SessionID, rawAreas, uuid.Nil)
	if err != nil {
		return uuid.Nil, e, nil, err
	}

	var existing int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM registrations WHERE event_id=$1 AND lower(trim(email))=$2 AND approval_status IN ('pending','approved') AND cancelled_at IS NULL`, e.ID, req.Email).Scan(&existing); err != nil {
		return uuid.Nil, e, nil, err
	}
	if err = checkContactQuota(e.AllowFamilyRegistration, e.MaxTicketsPerContact, existing, len(items)); err != nil {
		return uuid.Nil, e, nil, err
	}

	answers := req.Answers
	if answers == nil {
		answers = map[string]any{}
	}
	answersJSON, err := json.Marshal(answers)
	if err != nil {
		return uuid.Nil, e, nil, err
	}

	approvalStatus := models.ApprovalStatusApproved
	if e.RequireApproval {
		approvalStatus = models.ApprovalStatusPending
	}
	groupID := uuid.New()
	for i, member := range items {
		assigned := assignments[i]
		var regID uuid.UUID
		err = tx.QueryRowContext(ctx, `INSERT INTO registrations(event_id,registration_group_id,name,email,phone,session_id,area,gate,answers,approval_status,invite_id)
            VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`, e.ID, groupID, member.Name, req.Email, req.Phone, assigned.SessionID, assigned.Area, assigned.Gate, answersJSON, approvalStatus, inviteID).Scan(&regID)
		if err != nil {
			return uuid.Nil, e, nil, err
		}
		if !e.RequireApproval {
			encToken, encCode, err := r.encryptTicketCreds(creds[i].Token, creds[i].Code)
			if err != nil {
				return uuid.Nil, e, nil, err
			}
			if _, err = tx.ExecContext(ctx, `INSERT INTO tickets(registration_id,token_hash,code_hash,token,code) VALUES($1,$2,$3,$4,$5)`,
				regID, digest(creds[i].Token), digest(creds[i].Code), encToken, encCode); err != nil {
				return uuid.Nil, e, nil, err
			}
		}
	}

	if !e.RequireApproval {
		e.Registered += len(items)
		for _, assigned := range assignments {
			if assigned.Area == models.AreaIkhwan {
				e.IkhwanRegistered++
			}
			if assigned.Area == models.AreaAkhwat {
				e.AkhwatRegistered++
			}
		}
	} else {
		e.PendingApprovals += len(items)
	}
	if err = tx.Commit(); err != nil {
		return uuid.Nil, e, nil, err
	}
	return groupID, e, assignments, nil
}
