package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

type checkInRequestRecord struct {
	Fingerprint []byte
	Accepted    bool
}

type checkInSnapshot struct {
	Found        bool
	CheckedAt    time.Time
	CheckedOutAt sql.NullTime
	ReentryCount int
}

func checkInRequestFingerprint(s Scan) []byte {
	return digest(s.Token + "\x00" + s.Code + "\x00" + s.RegistrationID.String() + "\x00" + s.Gate)
}

func lookupCheckInRequestTx(ctx context.Context, tx *sql.Tx, eventID, userID, requestID uuid.UUID) (checkInRequestRecord, bool, error) {
	var rec checkInRequestRecord
	err := tx.QueryRowContext(ctx,
		`SELECT fingerprint, accepted FROM checkin_requests WHERE event_id=$1 AND user_id=$2 AND request_id=$3 FOR UPDATE`,
		eventID, userID, requestID,
	).Scan(&rec.Fingerprint, &rec.Accepted)
	if errors.Is(err, sql.ErrNoRows) {
		return rec, false, nil
	}
	return rec, err == nil, err
}

func lookupCheckInRequestDB(ctx context.Context, r *EventRepository, eventID, userID, requestID uuid.UUID) (checkInRequestRecord, bool, error) {
	var rec checkInRequestRecord
	err := r.queryRowContext(ctx,
		`SELECT fingerprint, accepted FROM checkin_requests WHERE event_id=$1 AND user_id=$2 AND request_id=$3`,
		eventID, userID, requestID,
	).Scan(&rec.Fingerprint, &rec.Accepted)
	if errors.Is(err, sql.ErrNoRows) {
		return rec, false, nil
	}
	return rec, err == nil, err
}

func lookupCheckInSnapshotTx(ctx context.Context, tx *sql.Tx, ticketID uuid.UUID) (checkInSnapshot, error) {
	var snap checkInSnapshot
	err := tx.QueryRowContext(ctx,
		`SELECT checked_at, checked_out_at, reentry_count FROM checkins WHERE ticket_id=$1`,
		ticketID,
	).Scan(&snap.CheckedAt, &snap.CheckedOutAt, &snap.ReentryCount)
	if errors.Is(err, sql.ErrNoRows) {
		return snap, nil
	}
	if err != nil {
		return snap, err
	}
	snap.Found = true
	return snap, nil
}

func lookupCheckInSnapshotDB(ctx context.Context, r *EventRepository, ticketID uuid.UUID) (checkInSnapshot, error) {
	var snap checkInSnapshot
	err := r.queryRowContext(ctx,
		`SELECT checked_at, checked_out_at, reentry_count FROM checkins WHERE ticket_id=$1`,
		ticketID,
	).Scan(&snap.CheckedAt, &snap.CheckedOutAt, &snap.ReentryCount)
	if errors.Is(err, sql.ErrNoRows) {
		return snap, nil
	}
	if err != nil {
		return snap, err
	}
	snap.Found = true
	return snap, nil
}

func applyCheckInReplay(result *models.CheckIn, accepted bool, snap checkInSnapshot) {
	if snap.Found {
		result.CheckedAt = snap.CheckedAt
		result.ReentryCount = snap.ReentryCount
		if snap.CheckedOutAt.Valid {
			t := snap.CheckedOutAt.Time
			result.CheckedOutAt = &t
		} else {
			result.CheckedOutAt = nil
		}
	}
	if accepted {
		result.Result = models.ScanStatusAccepted
		result.Message = ""
		return
	}
	result.Result = models.ScanStatusAlreadyCheckedIn
	result.Message = "Tiket sudah digunakan untuk check-in."
}
