package repositories

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func effectiveWaitlistOfferHours(configured int) int {
	if configured < models.MinWaitlistOfferHours || configured > models.MaxWaitlistOfferHours {
		return models.DefaultWaitlistOfferHours
	}
	return configured
}

func validateWaitlistClaimState(status string, expired bool) error {
	switch status {
	case models.WaitlistStatusClaimed:
		return apperr.New(apperr.KindConflict, "Penawaran daftar tunggu sudah diklaim.")
	case models.WaitlistStatusExpired:
		return apperr.New(apperr.KindConflict, "Batas waktu klaim daftar tunggu sudah habis.")
	case models.WaitlistStatusCancelled:
		return apperr.New(apperr.KindConflict, "Entri daftar tunggu sudah dibatalkan.")
	case models.WaitlistStatusOffered:
		if expired {
			return apperr.New(apperr.KindConflict, "Batas waktu klaim daftar tunggu sudah habis.")
		}
		return nil
	default:
		return apperr.New(apperr.KindConflict, "Penawaran daftar tunggu tidak aktif.")
	}
}

func newWaitlistClaimToken() (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

func expireWaitlistOffersTx(ctx context.Context, tx *sql.Tx, eventID uuid.UUID) (int, error) {
	res, err := tx.ExecContext(ctx, `
		UPDATE waitlist_entries
		SET status = $2, claim_token_hash = NULL, updated_at = now()
		WHERE event_id = $1 AND status = $3 AND offer_expires_at <= now()`,
		eventID, models.WaitlistStatusExpired, models.WaitlistStatusOffered,
	)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func canFitWaitlistCandidateTx(ctx context.Context, tx *sql.Tx, e models.Event, sessionID *uuid.UUID, area string) (bool, error) {
	if e.EnableAreaQuota {
		var capPtr *int
		var used int
		switch area {
		case models.AreaIkhwan:
			capPtr = e.IkhwanCapacity
			used = e.IkhwanRegistered
		case models.AreaAkhwat:
			capPtr = e.AkhwatCapacity
			used = e.AkhwatRegistered
		default:
			return false, nil
		}
		if capPtr != nil {
			var offeredInArea int
			if err := tx.QueryRowContext(ctx, `
				SELECT count(*) FROM waitlist_entries
				WHERE event_id = $1 AND area = $2 AND status = 'offered' AND offer_expires_at > now()`,
				e.ID, area,
			).Scan(&offeredInArea); err != nil {
				return false, err
			}
			if used+offeredInArea >= *capPtr {
				return false, nil
			}
		}
	}

	if sessionID != nil && *sessionID != uuid.Nil {
		var capPtr *int
		err := tx.QueryRowContext(ctx, `SELECT capacity FROM event_sessions WHERE event_id = $1 AND id = $2`, e.ID, *sessionID).Scan(&capPtr)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if capPtr != nil {
			var regCount, offCount int
			if err := tx.QueryRowContext(ctx, `
				SELECT
				  (SELECT count(*) FROM registrations WHERE event_id = $1 AND session_id = $2 AND cancelled_at IS NULL),
				  (SELECT count(*) FROM waitlist_entries WHERE event_id = $1 AND session_id = $2 AND status = 'offered' AND offer_expires_at > now())`,
				e.ID, *sessionID,
			).Scan(&regCount, &offCount); err != nil {
				return false, err
			}
			if regCount+offCount >= *capPtr {
				return false, nil
			}
		}
	}
	return true, nil
}

// offerNextWaitlistTx promotes the earliest eligible FIFO waiting entry to "offered".
// Caller must already hold events FOR UPDATE.
func offerNextWaitlistTx(ctx context.Context, tx *sql.Tx, eventID uuid.UUID) (*models.WaitlistOfferDispatch, error) {
	e, err := scanEvent(tx.QueryRowContext(ctx, publicEvents+" AND e.id=$1", eventID))
	if err != nil {
		if status, _ := apperr.From(err); status == 404 {
			return nil, nil
		}
		return nil, err
	}
	if e.Status != models.EventStatusPublished && e.Status != models.EventStatusClosed {
		return nil, nil
	}
	if e.Registered+e.WaitlistOffered >= e.Capacity {
		return nil, nil
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT w.id, w.event_id, w.session_id, coalesce(s.title, ''), w.area, w.name, w.email, w.phone,
		       w.status, w.created_at, w.updated_at
		FROM waitlist_entries w
		LEFT JOIN event_sessions s ON s.id = w.session_id
		WHERE w.event_id = $1 AND w.status = 'waiting'
		ORDER BY w.created_at ASC, w.id ASC
		FOR UPDATE OF w`, eventID)
	if err != nil {
		return nil, err
	}
	candidates, err := collectRows(rows, func(row rowScanner) (models.WaitlistEntry, error) {
		var item models.WaitlistEntry
		err := row.Scan(&item.ID, &item.EventID, &item.SessionID, &item.SessionTitle, &item.Area,
			&item.Name, &item.Email, &item.Phone, &item.Status, &item.CreatedAt, &item.UpdatedAt)
		return item, err
	})
	if err != nil {
		return nil, err
	}

	offerHours := effectiveWaitlistOfferHours(e.WaitlistOfferHours)
	for _, candidate := range candidates {
		fits, err := canFitWaitlistCandidateTx(ctx, tx, e, candidate.SessionID, candidate.Area)
		if err != nil {
			return nil, err
		}
		if !fits {
			continue
		}
		claimToken, err := newWaitlistClaimToken()
		if err != nil {
			return nil, err
		}
		err = tx.QueryRowContext(ctx, `
			UPDATE waitlist_entries
			SET status = $2,
			    claim_token_hash = $3,
			    offered_at = now(),
			    offer_expires_at = now() + make_interval(hours => $4),
			    updated_at = now()
			WHERE id = $1
			RETURNING status, offered_at, offer_expires_at, updated_at`,
			candidate.ID, models.WaitlistStatusOffered, digest(claimToken), offerHours,
		).Scan(&candidate.Status, &candidate.OfferedAt, &candidate.OfferExpiresAt, &candidate.UpdatedAt)
		if err != nil {
			return nil, err
		}
		return &models.WaitlistOfferDispatch{
			Entry:      candidate,
			ClaimToken: claimToken,
		}, nil
	}
	return nil, nil
}

func waitlistJoinEligible(e models.Event, area string, areaOffered int, sessionCap *int, sessionReg, sessionOffered int) bool {
	if e.Registered+e.WaitlistOffered >= e.Capacity {
		return true
	}
	if e.EnableAreaQuota {
		switch area {
		case models.AreaIkhwan:
			if e.IkhwanCapacity != nil && e.IkhwanRegistered+areaOffered >= *e.IkhwanCapacity {
				return true
			}
		case models.AreaAkhwat:
			if e.AkhwatCapacity != nil && e.AkhwatRegistered+areaOffered >= *e.AkhwatCapacity {
				return true
			}
		}
	}
	if sessionCap != nil && sessionReg+sessionOffered >= *sessionCap {
		return true
	}
	return false
}

func (r *EventRepository) JoinWaitlist(ctx context.Context, slug string, req models.WaitlistJoinRequest) (models.WaitlistEntry, models.Event, error) {
	var entry models.WaitlistEntry
	var e models.Event
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return entry, e, err
	}
	defer tx.Rollback()

	var open bool
	err = tx.QueryRowContext(ctx, `
		SELECT id, status='published' AND registration_opens_at<=clock_timestamp()
		       AND registration_closes_at>clock_timestamp()
		FROM events WHERE slug=$1 FOR UPDATE`, slug).Scan(&e.ID, &open)
	if err != nil {
		return entry, e, translateNotFound("events", err)
	}
	if !open {
		return entry, e, apperr.New(apperr.KindConflict, "Pendaftaran belum dibuka atau sudah ditutup.")
	}
	if _, err = expireWaitlistOffersTx(ctx, tx, e.ID); err != nil {
		return entry, e, err
	}
	e, err = scanEvent(tx.QueryRowContext(ctx, publicEvents+" AND e.id=$1", e.ID))
	if err != nil {
		return entry, e, err
	}

	inviteID, err := consumeInviteTx(ctx, tx, e.ID, e.IsPrivate, req.InviteCode, req.InviteToken, 1)
	if err != nil {
		return entry, e, err
	}

	area, err := normalizeArea(req.Area)
	if err != nil {
		return entry, e, err
	}
	if e.EnableAreaQuota && area == "" {
		return entry, e, apperr.New(apperr.KindBadRequest, "Pilih area ikhwan atau akhwat.")
	}
	if !e.EnableAreaQuota {
		area = ""
	}

	var areaOffered int
	if e.EnableAreaQuota && area != "" {
		if err = tx.QueryRowContext(ctx, `
			SELECT count(*) FROM waitlist_entries
			WHERE event_id = $1 AND area = $2 AND status = 'offered' AND offer_expires_at > now()`,
			e.ID, area,
		).Scan(&areaOffered); err != nil {
			return entry, e, err
		}
	}

	var sessionID *uuid.UUID
	var sessionTitle string
	var sessionCap *int
	var sessionReg, sessionOffered int
	if req.SessionID != nil && *req.SessionID != uuid.Nil {
		err = tx.QueryRowContext(ctx, `SELECT id, title, capacity FROM event_sessions WHERE event_id=$1 AND id=$2`, e.ID, *req.SessionID).Scan(req.SessionID, &sessionTitle, &sessionCap)
		if errors.Is(err, sql.ErrNoRows) {
			return entry, e, apperr.New(apperr.KindBadRequest, "Sesi acara tidak ditemukan.")
		}
		if err != nil {
			return entry, e, err
		}
		idCopy := *req.SessionID
		sessionID = &idCopy
		if sessionCap != nil {
			if err = tx.QueryRowContext(ctx, `
				SELECT
				  (SELECT count(*) FROM registrations WHERE event_id = $1 AND session_id = $2 AND approval_status = 'approved' AND cancelled_at IS NULL),
				  (SELECT count(*) FROM waitlist_entries WHERE event_id = $1 AND session_id = $2 AND status = 'offered' AND offer_expires_at > now())`,
				e.ID, *sessionID,
			).Scan(&sessionReg, &sessionOffered); err != nil {
				return entry, e, err
			}
		}
	}

	if !waitlistJoinEligible(e, area, areaOffered, sessionCap, sessionReg, sessionOffered) {
		return entry, e, apperr.New(apperr.KindConflict, "Kuota acara masih tersedia. Silakan daftar langsung.")
	}

	var existingReg int
	if err = tx.QueryRowContext(ctx, `
		SELECT count(*) FROM registrations
		WHERE event_id=$1 AND lower(trim(email))=$2 AND approval_status IN ('pending','approved') AND cancelled_at IS NULL`, e.ID, req.Email,
	).Scan(&existingReg); err != nil {
		return entry, e, err
	}
	if err = checkContactQuota(e.AllowFamilyRegistration, e.MaxTicketsPerContact, existingReg, 1); err != nil {
		return entry, e, err
	}

	answers := req.Answers
	if answers == nil {
		answers = map[string]any{}
	}
	answersJSON, err := json.Marshal(answers)
	if err != nil {
		return entry, e, err
	}

	err = tx.QueryRowContext(ctx, `
		INSERT INTO waitlist_entries(event_id, session_id, area, name, email, phone, answers, invite_id, status)
		VALUES($1, $2, $3, $4, $5, $6, $7, $8, 'waiting')
		RETURNING id, event_id, session_id, area, name, email, phone, invite_id, status, created_at, updated_at`,
		e.ID, sessionID, area, req.Name, req.Email, req.Phone, answersJSON, inviteID,
	).Scan(&entry.ID, &entry.EventID, &entry.SessionID, &entry.Area, &entry.Name, &entry.Email, &entry.Phone, &entry.InviteID, &entry.Status, &entry.CreatedAt, &entry.UpdatedAt)
	if err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			return entry, e, apperr.New(apperr.KindConflict, "Email ini sudah berada di daftar tunggu.")
		}
		return entry, e, err
	}
	entry.Answers = answers
	entry.SessionTitle = sessionTitle

	if err = tx.QueryRowContext(ctx, `
		SELECT count(*) FROM waitlist_entries
		WHERE event_id=$1 AND status='waiting' AND (created_at, id) <= ($2, $3)`,
		e.ID, entry.CreatedAt, entry.ID,
	).Scan(&entry.Position); err != nil {
		return entry, e, err
	}
	return entry, e, tx.Commit()
}

func (r *EventRepository) PreviewWaitlistOffer(ctx context.Context, slug, claimToken string) (models.WaitlistOfferPreview, error) {
	var out models.WaitlistOfferPreview
	var expires sql.NullTime
	err := r.queryRowContext(ctx, `
		SELECT w.name, w.email, coalesce(s.title, ''), w.area, w.status, w.offer_expires_at
		FROM waitlist_entries w
		JOIN events e ON e.id = w.event_id
		LEFT JOIN event_sessions s ON s.id = w.session_id
		WHERE e.slug = $1 AND w.claim_token_hash = $2`,
		slug, digest(claimToken),
	).Scan(&out.Name, &out.Email, &out.SessionTitle, &out.Area, &out.Status, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return out, apperr.New(apperr.KindNotFound, "Tautan klaim daftar tunggu tidak valid atau sudah kedaluwarsa.")
	}
	if err != nil {
		return out, err
	}
	if expires.Valid {
		t := expires.Time
		out.OfferExpiresAt = &t
	}
	expired := expires.Valid && !expires.Time.After(time.Now())
	if err = validateWaitlistClaimState(out.Status, expired); err != nil {
		return out, err
	}
	return out, nil
}

// ClaimWaitlistOffer atomically converts an offered waitlist spot into a confirmed registration & ticket.
func (r *EventRepository) ClaimWaitlistOffer(
	ctx context.Context,
	slug, claimToken, ticketToken, ticketCode string,
) (models.Event, models.WaitlistEntry, models.TicketAssignment, error) {
	var e models.Event
	var entry models.WaitlistEntry
	var assigned models.TicketAssignment
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return e, entry, assigned, err
	}
	defer tx.Rollback()

	var eventID uuid.UUID
	var status string
	err = tx.QueryRowContext(ctx, `SELECT id, status FROM events WHERE slug=$1 FOR UPDATE`, slug).Scan(&eventID, &status)
	if err != nil {
		return e, entry, assigned, translateNotFound("events", err)
	}
	if status != models.EventStatusPublished && status != models.EventStatusClosed {
		return e, entry, assigned, apperr.New(apperr.KindConflict, "Acara tidak menerima klaim daftar tunggu saat ini.")
	}

	var expires sql.NullTime
	var answersJSON []byte
	err = tx.QueryRowContext(ctx, `
		SELECT w.id, w.event_id, w.session_id, coalesce(s.title, ''), w.area, w.name, w.email, w.phone,
		       w.answers, w.invite_id, w.status, w.offer_expires_at, w.created_at
		FROM waitlist_entries w
		LEFT JOIN event_sessions s ON s.id = w.session_id
		WHERE w.event_id = $1 AND w.claim_token_hash = $2
		FOR UPDATE OF w`,
		eventID, digest(claimToken),
	).Scan(&entry.ID, &entry.EventID, &entry.SessionID, &entry.SessionTitle, &entry.Area,
		&entry.Name, &entry.Email, &entry.Phone, &answersJSON, &entry.InviteID, &entry.Status, &expires, &entry.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return e, entry, assigned, apperr.New(apperr.KindNotFound, "Tautan klaim daftar tunggu tidak valid atau sudah kedaluwarsa.")
	}
	if err != nil {
		return e, entry, assigned, err
	}
	if len(answersJSON) == 0 {
		answersJSON = []byte("{}")
	}
	expired := expires.Valid && !expires.Time.After(time.Now())
	if err = validateWaitlistClaimState(entry.Status, expired); err != nil {
		return e, entry, assigned, err
	}

	e, err = scanEvent(tx.QueryRowContext(ctx, publicEvents+" AND e.id=$1", eventID))
	if err != nil {
		return e, entry, assigned, err
	}
	if !e.RequireApproval && e.Registered >= e.Capacity {
		return e, entry, assigned, apperr.New(apperr.KindConflict, "Kuota acara sudah penuh.")
	}

	assigned, err = resolveRegistrationAssignmentTx(ctx, tx, e, entry.SessionID, entry.Area, 1, entry.ID)
	if err != nil {
		return e, entry, assigned, err
	}

	email := strings.ToLower(strings.TrimSpace(entry.Email))
	var existing int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM registrations WHERE event_id=$1 AND lower(trim(email))=$2 AND approval_status IN ('pending','approved') AND cancelled_at IS NULL`, e.ID, email).Scan(&existing); err != nil {
		return e, entry, assigned, err
	}
	if err = checkContactQuota(e.AllowFamilyRegistration, e.MaxTicketsPerContact, existing, 1); err != nil {
		return e, entry, assigned, err
	}

	approvalStatus := models.ApprovalStatusApproved
	if e.RequireApproval {
		approvalStatus = models.ApprovalStatusPending
	}
	var regID uuid.UUID
	err = tx.QueryRowContext(ctx, `
		INSERT INTO registrations(event_id, name, email, phone, session_id, area, gate, answers, approval_status, invite_id)
		VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
		e.ID, entry.Name, email, entry.Phone, assigned.SessionID, assigned.Area, assigned.Gate, answersJSON, approvalStatus, entry.InviteID,
	).Scan(&regID)
	if err != nil {
		return e, entry, assigned, err
	}
	if !e.RequireApproval {
		encToken, encCode, err := r.encryptTicketCreds(ticketToken, ticketCode)
		if err != nil {
			return e, entry, assigned, err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO tickets(registration_id, token_hash, code_hash, token, code) VALUES($1, $2, $3, $4, $5)`,
			regID, digest(ticketToken), digest(ticketCode), encToken, encCode); err != nil {
			return e, entry, assigned, err
		}
		e.Registered++
	} else {
		e.PendingApprovals++
	}
	err = tx.QueryRowContext(ctx, `
		UPDATE waitlist_entries
		SET status = $2, claimed_at = now(), claim_token_hash = NULL, registration_id = $3, updated_at = now()
		WHERE id = $1
		RETURNING status, claimed_at, registration_id, updated_at`,
		entry.ID, models.WaitlistStatusClaimed, regID,
	).Scan(&entry.Status, &entry.ClaimedAt, &entry.RegistrationID, &entry.UpdatedAt)
	if err != nil {
		return e, entry, assigned, err
	}
	return e, entry, assigned, tx.Commit()
}
