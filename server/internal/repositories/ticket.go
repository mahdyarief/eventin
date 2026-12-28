package repositories

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func digest(value string) []byte {
	sum := sha256.Sum256([]byte(value))
	return sum[:]
}

func (r *EventRepository) Register(ctx context.Context, slug string, guest models.Registration, token, code string) (models.Event, models.TicketAssignment, error) {
	var e models.Event
	var assigned models.TicketAssignment
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return e, assigned, err
	}
	defer tx.Rollback()

	// Count in a separate statement so a lock wait cannot leave an old MVCC snapshot.
	var open bool
	err = tx.QueryRowContext(ctx, `SELECT id,status='published' AND registration_opens_at<=clock_timestamp()
        AND registration_closes_at>clock_timestamp() FROM events WHERE slug=$1 FOR UPDATE`, slug).Scan(&e.ID, &open)
	if err != nil {
		return e, assigned, translateNotFound("events", err)
	}
	if !open {
		return e, assigned, apperr.New(apperr.KindConflict, "Pendaftaran belum dibuka atau sudah ditutup.")
	}
	e, err = scanEvent(tx.QueryRowContext(ctx, publicEvents+" AND e.id=$1", e.ID))
	if err != nil {
		return e, assigned, err
	}
	inviteID, err := consumeInviteTx(ctx, tx, e.ID, e.IsPrivate, guest.InviteCode, guest.InviteToken, 1)
	if err != nil {
		return e, assigned, err
	}
	if !e.RequireApproval && e.Registered+e.WaitlistOffered >= e.Capacity {
		return e, assigned, apperr.New(apperr.KindConflict, "Kuota acara sudah penuh.")
	}

	assigned, err = resolveRegistrationAssignmentTx(ctx, tx, e, guest.SessionID, guest.Area, 1, uuid.Nil)
	if err != nil {
		return e, assigned, err
	}

	var existing int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM registrations WHERE event_id=$1 AND lower(trim(email))=$2 AND approval_status IN ('pending','approved') AND cancelled_at IS NULL`, e.ID, guest.Email).Scan(&existing); err != nil {
		return e, assigned, err
	}
	if err = checkContactQuota(e.AllowFamilyRegistration, e.MaxTicketsPerContact, existing, 1); err != nil {
		return e, assigned, err
	}

	answers := guest.Answers
	if answers == nil {
		answers = map[string]any{}
	}
	answersJSON, err := json.Marshal(answers)
	if err != nil {
		return e, assigned, err
	}

	approvalStatus := models.ApprovalStatusApproved
	if e.RequireApproval {
		approvalStatus = models.ApprovalStatusPending
	}
	var registration uuid.UUID
	err = tx.QueryRowContext(ctx, `INSERT INTO registrations(event_id,name,email,phone,session_id,area,gate,answers,approval_status,invite_id)
        VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`, e.ID, guest.Name, guest.Email, guest.Phone, assigned.SessionID, assigned.Area, assigned.Gate, answersJSON, approvalStatus, inviteID).Scan(&registration)
	if err != nil {
		return e, assigned, err
	}
	if !e.RequireApproval {
		encToken, encCode, err := r.encryptTicketCreds(token, code)
		if err != nil {
			return e, assigned, err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO tickets(registration_id,token_hash,code_hash,token,code) VALUES($1,$2,$3,$4,$5)", registration, digest(token), digest(code), encToken, encCode); err != nil {
			return e, assigned, err
		}
		e.Registered++
		if assigned.Area == models.AreaIkhwan {
			e.IkhwanRegistered++
		}
		if assigned.Area == models.AreaAkhwat {
			e.AkhwatRegistered++
		}
	} else {
		e.PendingApprovals++
	}
	return e, assigned, tx.Commit()
}

func buildRecoveryQuery(registrationID uuid.UUID) (string, bool) {
	if registrationID != uuid.Nil {
		return `UPDATE tickets t SET recovery_hash=$3,recovery_expires_at=now()+interval '30 minutes'
        FROM registrations r JOIN events e ON e.id=r.event_id
        WHERE t.registration_id=r.id AND e.slug=$1 AND lower(trim(r.email))=$2 AND r.id=$4 AND e.status IN ('published','closed') AND t.revoked_at IS NULL
        AND (t.recovery_expires_at IS NULL OR t.recovery_expires_at < now()+interval '29 minutes')
        AND NOT EXISTS (SELECT 1 FROM checkins c WHERE c.ticket_id=t.id AND c.status <> 'undone')
        RETURNING r.event_id`, true
	}
	return `UPDATE tickets t SET recovery_hash=$3,recovery_expires_at=now()+interval '30 minutes'
        FROM registrations r JOIN events e ON e.id=r.event_id
        WHERE t.registration_id=r.id AND e.slug=$1 AND lower(trim(r.email))=$2 AND e.status IN ('published','closed') AND t.revoked_at IS NULL
        AND NOT EXISTS (SELECT 1 FROM registrations other WHERE other.event_id=r.event_id AND other.id<>r.id AND lower(trim(other.email))=$2)
        AND (t.recovery_expires_at IS NULL OR t.recovery_expires_at < now()+interval '29 minutes')
        AND NOT EXISTS (SELECT 1 FROM checkins c WHERE c.ticket_id=t.id AND c.status <> 'undone')
        RETURNING r.event_id`, false
}

func (r *EventRepository) RequestRecovery(ctx context.Context, slug, email, token string, registrationID uuid.UUID) (uuid.UUID, bool, error) {
	var eventID uuid.UUID
	query, hasRegID := buildRecoveryQuery(registrationID)
	args := []any{slug, email, digest(token)}
	if hasRegID {
		args = append(args, registrationID)
	}
	err := r.queryRowContext(ctx, query, args...).Scan(&eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	return eventID, true, nil
}

func (r *EventRepository) MemberTickets(ctx context.Context, email string) ([]models.MemberTicket, error) {
	rows, err := r.queryContext(ctx, `SELECT `+eventColumns+`, '', reg.id, reg.name, coalesce(s.title, ''), reg.area,
 COALESCE(NULLIF(reg.gate, ''), e.gate), reg.rsvp_status, ci.checked_at, reg.cancelled_at, ticket.revoked_at IS NOT NULL
 FROM registrations reg JOIN events e ON e.id=reg.event_id
 JOIN tickets ticket ON ticket.registration_id=reg.id
 LEFT JOIN event_sessions s ON s.id=reg.session_id
 LEFT JOIN checkins ci ON ci.ticket_id=ticket.id AND ci.status <> 'undone'
 WHERE lower(trim(reg.email))=$1 AND e.status<>'draft' ORDER BY e.starts_at DESC,e.id,reg.created_at ASC,reg.id`, email)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (models.MemberTicket, error) {
		var ticket models.MemberTicket
		var regID uuid.UUID
		fields := append(eventFields(&ticket.Event), &regID, &ticket.Name, &ticket.SessionTitle, &ticket.Area, &ticket.Gate, &ticket.RSVPStatus, &ticket.CheckedAt, &ticket.CancelledAt, &ticket.Revoked)
		err := row.Scan(fields...)
		if err == nil {
			ticket.RegistrationID = &regID
		}
		return ticket, err
	})
}

func validateMemberReplaceCount(count int, registrationID uuid.UUID) error {
	if registrationID == uuid.Nil && count > 1 {
		return apperr.New(apperr.KindConflict, "Terdapat beberapa tiket untuk email ini. Pilih registration_id tiket yang ingin diganti.")
	}
	return nil
}

func buildMemberReplaceCondition(registrationID uuid.UUID) (string, bool) {
	if registrationID != uuid.Nil {
		return `lower(trim(r.email))=$2 AND r.id=$3`, true
	}
	// Reject ambiguous multi-ticket contacts unless registration_id is specified.
	return `lower(trim(r.email))=$2 AND NOT EXISTS(
    SELECT 1 FROM registrations other WHERE other.event_id=r.event_id AND other.id<>r.id AND lower(trim(other.email))=$2)`, false
}

func (r *EventRepository) Replace(ctx context.Context, slug, recovery, token, code string) (models.Registration, error) {
	return r.replace(ctx, slug, `t.recovery_hash=$2 AND t.recovery_expires_at>now()`, []any{slug, digest(recovery)}, token, code)
}

func (r *EventRepository) ReplaceMemberTicket(ctx context.Context, slug, email string, registrationID uuid.UUID, token, code string) (models.Registration, error) {
	if registrationID == uuid.Nil {
		var count int
		if err := r.queryRowContext(ctx, `SELECT count(*) FROM registrations r JOIN events e ON e.id=r.event_id
			JOIN tickets t ON t.registration_id=r.id
			WHERE e.slug=$1 AND e.status IN ('published','closed') AND t.revoked_at IS NULL AND lower(trim(r.email))=$2`,
			slug, email).Scan(&count); err != nil {
			return models.Registration{}, err
		}
		if err := validateMemberReplaceCount(count, registrationID); err != nil {
			return models.Registration{}, err
		}
	}
	cond, hasRegID := buildMemberReplaceCondition(registrationID)
	args := []any{slug, email}
	if hasRegID {
		args = append(args, registrationID)
	}
	return r.replace(ctx, slug, cond, args, token, code)
}

func (r *EventRepository) replace(ctx context.Context, slug, condition string, args []any, token, code string) (models.Registration, error) {
	_ = slug
	var guest models.Registration
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return guest, err
	}
	defer tx.Rollback()
	var id uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT t.id,r.name,r.email FROM tickets t JOIN registrations r ON r.id=t.registration_id
        JOIN events e ON e.id=r.event_id WHERE e.slug=$1 AND e.status IN ('published','closed')
        AND t.revoked_at IS NULL AND `+condition+` FOR UPDATE OF t`, args...).Scan(&id, &guest.Name, &guest.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return guest, apperr.New(apperr.KindNotFound, "Tiket tidak tersedia atau tautan kedaluwarsa.")
	}
	if err != nil {
		return guest, err
	}
	encToken, encCode, err := r.encryptTicketCreds(token, code)
	if err != nil {
		return guest, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE tickets SET token_hash=$2,code_hash=$3,token=$4,code=$5,recovery_hash=NULL,recovery_expires_at=NULL
        WHERE id=$1 AND NOT EXISTS (SELECT 1 FROM checkins WHERE ticket_id=$1 AND status <> 'undone')`, id, digest(token), digest(code), encToken, encCode)
	if err != nil {
		return guest, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return guest, err
	}
	if n == 0 {
		return guest, apperr.New(apperr.KindConflict, "Tiket sudah digunakan.")
	}
	return guest, tx.Commit()
}

type Scan struct {
	EventID, UserID, RequestID, RegistrationID uuid.UUID
	Token, Code, Gate                          string
	// GlobalRole is the event role an unassigned caller acts with, from
	// global check-in permissions; "" refuses unassigned callers.
	GlobalRole string
	// FixedGate pins the scan to one gate, overriding the scanner's own
	// assignment; public check-in links use it.
	FixedGate string
}

func (r *EventRepository) CheckIn(ctx context.Context, s Scan) (models.CheckIn, error) {
	var result models.CheckIn
	method := scanMethod(s)
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	access, err := loadStaffAccessTx(ctx, tx, s.EventID, s.UserID, s.GlobalRole)
	if err != nil {
		return result, err
	}
	access = pinGate(access, s.FixedGate)
	effectiveGate, _ := effectiveCheckInGate(access, s.Gate)

	meta, found, err := lookupTicketMetaTx(ctx, tx, s)
	if err != nil {
		return result, err
	}
	if !found {
		_ = tx.Rollback()
		msg := "Tiket tidak valid untuk acara ini."
		_ = r.insertScanLog(ctx, models.ScanLog{
			EventID:   s.EventID,
			ScannedBy: s.UserID,
			Gate:      effectiveGate,
			Method:    method,
			Status:    models.ScanStatusDenied,
			Message:   msg,
		})
		return result, apperr.New(apperr.KindNotFound, "%s", msg)
	}

	gate, status, msg := evaluateCheckInAccess(s.EventID, access, s.Gate, meta)
	if status != models.ScanStatusAccepted {
		_ = tx.Rollback()
		_ = r.insertScanLog(ctx, buildDeniedScanLog(s, gate, method, status, msg, meta))
		return result, checkInAccessError(status, msg)
	}

	ticket := meta.TicketID
	regID := meta.RegistrationID
	result.RegistrationID = &regID
	result.Name = meta.Name
	result.Gate = gate
	result.SessionTitle = meta.SessionTitle
	result.Result = models.ScanStatusAccepted

	var input []byte
	if s.RequestID != uuid.Nil {
		input = checkInRequestFingerprint(s)
		// Check and lock any prior idempotency record BEFORE mutating checkins,
		// so replaying an old success after undo/check-out never reactivates attendance.
		existingReq, reqFound, reqErr := lookupCheckInRequestTx(ctx, tx, s.EventID, s.UserID, s.RequestID)
		if reqErr != nil {
			return result, reqErr
		}
		if reqFound {
			if !bytes.Equal(input, existingReq.Fingerprint) {
				return result, apperr.New(apperr.KindConflict, "ID permintaan telah digunakan dengan data lain.")
			}
			snap, snapErr := lookupCheckInSnapshotTx(ctx, tx, ticket)
			if snapErr != nil {
				return result, snapErr
			}
			applyCheckInReplay(&result, existingReq.Accepted, snap)
			return result, tx.Commit()
		}
	}

	var existingStatus, prevGate string
	var prevCheckedAt time.Time
	var prevCheckedOutAt sql.NullTime
	var reentryCount int
	lookupErr := tx.QueryRowContext(ctx,
		`SELECT status, checked_at, checked_out_at, gate, reentry_count FROM checkins WHERE ticket_id=$1 FOR UPDATE`,
		ticket,
	).Scan(&existingStatus, &prevCheckedAt, &prevCheckedOutAt, &prevGate, &reentryCount)
	if lookupErr != nil && !errors.Is(lookupErr, sql.ErrNoRows) {
		return result, lookupErr
	}
	if errors.Is(lookupErr, sql.ErrNoRows) {
		existingStatus = ""
	}

	transition := ResolveCheckInTransition(existingStatus, meta.AllowReentry)
	logStatus := transition.ScanStatus
	logMsg := transition.Message
	if transition.Allowed {
		if existingStatus == "" {
			err = tx.QueryRowContext(ctx, `
				INSERT INTO checkins(ticket_id, checked_by, gate, status, reentry_count)
				VALUES($1, $2, $3, 'checked_in', 0)
				RETURNING checked_at, reentry_count`,
				ticket, s.UserID, gate,
			).Scan(&result.CheckedAt, &result.ReentryCount)
		} else {
			inc := 0
			if transition.IncrementReentr {
				inc = 1
			}
			err = tx.QueryRowContext(ctx, `
				UPDATE checkins
				SET checked_by = $2,
				    checked_at = clock_timestamp(),
				    gate = $3,
				    status = 'checked_in',
				    checked_out_at = NULL,
				    checked_out_by = NULL,
				    checked_out_gate = '',
				    reentry_count = reentry_count + $4
				WHERE ticket_id = $1
				RETURNING checked_at, reentry_count`,
				ticket, s.UserID, gate, inc,
			).Scan(&result.CheckedAt, &result.ReentryCount)
		}
		if err != nil {
			return result, err
		}
		if transition.IsReentry {
			result.Message = transition.Message
			audit := models.CheckInAuditLog{
				EventID:           s.EventID,
				TicketID:          &ticket,
				RegistrationID:    meta.RegistrationID,
				Action:            models.CheckInAuditReentry,
				ActorID:           s.UserID,
				Gate:              gate,
				Reason:            "Masuk kembali sesuai aturan acara.",
				PreviousCheckedAt: &prevCheckedAt,
				PreviousGate:      prevGate,
				PreviousStatus:    existingStatus,
			}
			if err = insertCheckInAuditTx(ctx, tx, &audit); err != nil {
				return result, err
			}
		}
	} else {
		result.Result = models.ScanStatusAlreadyCheckedIn
		result.CheckedAt = prevCheckedAt
		result.ReentryCount = reentryCount
		result.Message = transition.Message
		if prevCheckedOutAt.Valid {
			t := prevCheckedOutAt.Time
			result.CheckedOutAt = &t
		}
	}

	if s.RequestID != uuid.Nil {
		// A replay after a lost response must return the first outcome, even across processes.
		res, insertErr := tx.ExecContext(ctx, `
			INSERT INTO checkin_requests(event_id,user_id,request_id,ticket_id,fingerprint,accepted)
			VALUES($1,$2,$3,$4,$5,$6)
			ON CONFLICT(event_id,user_id,request_id) DO NOTHING`,
			s.EventID, s.UserID, s.RequestID, ticket, input, result.Result == models.ScanStatusAccepted,
		)
		if insertErr != nil {
			return result, insertErr
		}
		rows, rowsErr := res.RowsAffected()
		if rowsErr != nil {
			return result, rowsErr
		}
		if rows == 0 {
			// Another concurrent request won the same idempotency key: roll back
			// our checkins/audit mutation and return the winning outcome.
			_ = tx.Rollback()
			existingReq, reqFound, reqErr := lookupCheckInRequestDB(ctx, r, s.EventID, s.UserID, s.RequestID)
			if reqErr != nil {
				return result, reqErr
			}
			if !reqFound || !bytes.Equal(input, existingReq.Fingerprint) {
				return result, apperr.New(apperr.KindConflict, "ID permintaan telah digunakan dengan data lain.")
			}
			snap, snapErr := lookupCheckInSnapshotDB(ctx, r, ticket)
			if snapErr != nil {
				return result, snapErr
			}
			applyCheckInReplay(&result, existingReq.Accepted, snap)
			return result, nil
		}
	}
	if err = insertScanLogTx(ctx, tx, models.ScanLog{
		EventID:        s.EventID,
		TicketID:       &ticket,
		RegistrationID: &meta.RegistrationID,
		SessionID:      meta.SessionID,
		ScannedBy:      s.UserID,
		Gate:           gate,
		Method:         method,
		Status:         logStatus,
		Message:        logMsg,
		AttendeeName:   meta.Name,
	}); err != nil {
		return result, err
	}
	return result, tx.Commit()
}

type TicketPreviewData struct {
	Name             string
	TicketHolderInfo string
	SessionTitle     string
	Area             string
	Gate             string
	RSVPStatus       string
	RSVPUpdatedAt    *time.Time
	CheckedAt        *time.Time
}

func (r *EventRepository) VerifyTicket(ctx context.Context, slug, token string) (TicketPreviewData, error) {
	var data TicketPreviewData
	err := r.queryRowContext(ctx, `SELECT r.name, e.ticket_holder_info, coalesce(s.title, ''), r.area,
   COALESCE(NULLIF(r.gate, ''), e.gate), r.rsvp_status, r.rsvp_updated_at, c.checked_at
   FROM tickets t JOIN registrations r ON r.id=t.registration_id
   JOIN events e ON e.id=r.event_id
   LEFT JOIN event_sessions s ON s.id=r.session_id
   LEFT JOIN checkins c ON c.ticket_id=t.id AND c.status <> 'undone'
   WHERE e.slug=$1 AND e.status IN ('published','closed','cancelled') AND t.token_hash=$2 AND t.revoked_at IS NULL`,
		slug, digest(token)).Scan(&data.Name, &data.TicketHolderInfo, &data.SessionTitle, &data.Area, &data.Gate, &data.RSVPStatus, &data.RSVPUpdatedAt, &data.CheckedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return data, apperr.New(apperr.KindNotFound, "Tiket tidak valid untuk acara ini.")
	}
	return data, err
}
