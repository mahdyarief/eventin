package repositories

import (
	"context"
	"encoding/hex"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"eventin/internal/models"
)

// Only approved registrations with a ticket can ever pass a scan, so the
// manifest leaves pending and rejected ones out: a scanner reports them as
// "not found", the same answer the server would give.
const offlineManifestQuery = `
 SELECT t.code_hash, t.token_hash, r.name, r.session_id,
        COALESCE(NULLIF(r.gate, ''), e.gate),
        (r.cancelled_at IS NOT NULL), (t.revoked_at IS NOT NULL),
        coalesce(c.status, ''),
        GREATEST(r.created_at, r.cancelled_at, t.revoked_at, c.checked_at, c.checked_out_at)
 FROM registrations r
 JOIN events e ON e.id = r.event_id
 JOIN tickets t ON t.registration_id = r.id
 LEFT JOIN checkins c ON c.ticket_id = t.id
 WHERE r.event_id = $1 AND r.approval_status = $2
 ORDER BY r.id`

type offlineTicketRow struct {
	codeHash, tokenHash []byte
	name                string
	sessionID           *uuid.UUID
	gate                string
	cancelled, revoked  bool
	checkInState        string
	updatedAt           time.Time
}

// OfflineManifest lists the event's tickets for offline validation; the
// caller must already hold checkin.scan in the event.
func (r *EventRepository) OfflineManifest(ctx context.Context, eventID uuid.UUID) (models.OfflineManifest, error) {
	manifest := models.OfflineManifest{EventID: eventID, GeneratedAt: time.Now().UTC()}
	rows, err := r.queryContext(ctx, offlineManifestQuery, eventID, models.ApprovalStatusApproved)
	if err != nil {
		return manifest, err
	}
	manifest.Tickets, err = collectRows(rows, func(row rowScanner) (models.OfflineManifestTicket, error) {
		var t offlineTicketRow
		if err := row.Scan(&t.codeHash, &t.tokenHash, &t.name, &t.sessionID, &t.gate,
			&t.cancelled, &t.revoked, &t.checkInState, &t.updatedAt); err != nil {
			return models.OfflineManifestTicket{}, err
		}
		return toOfflineManifestTicket(t), nil
	})
	return manifest, err
}

func toOfflineManifestTicket(t offlineTicketRow) models.OfflineManifestTicket {
	return models.OfflineManifestTicket{
		CodeHash:  hex.EncodeToString(t.codeHash),
		TokenHash: hex.EncodeToString(t.tokenHash),
		Status:    offlineTicketStatus(t),
		SessionID: t.sessionID,
		Gate:      t.gate,
		Initials:  nameInitials(t.name),
		UpdatedAt: t.updatedAt.UTC(),
	}
}

// offlineTicketStatus mirrors the server's scan order: cancellation and
// revocation beat any check-in, and a check-out still counts as attended.
func offlineTicketStatus(t offlineTicketRow) string {
	switch {
	case t.cancelled:
		return models.OfflineTicketCancelled
	case t.revoked:
		return models.OfflineTicketRevoked
	case t.checkInState == models.CheckInStateCheckedIn, t.checkInState == models.CheckInStateCheckedOut:
		return models.OfflineTicketCheckedIn
	default:
		return models.OfflineTicketActive
	}
}

// nameInitials keeps at most three initials ("Budi Santoso" -> "B.S.") so a
// lost device does not leak the attendee list.
func nameInitials(name string) string {
	var b strings.Builder
	for i, word := range strings.Fields(name) {
		if i == 3 {
			break
		}
		r, _ := utf8.DecodeRuneInString(word)
		b.WriteRune(unicode.ToUpper(r))
		b.WriteByte('.')
	}
	return b.String()
}
