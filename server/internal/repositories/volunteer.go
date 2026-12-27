package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

const volunteerSelect = `
	SELECT v.id, v.event_id, v.name, v.phone, v.email, v.role, v.status, v.notes,
	       (SELECT count(*) FROM event_volunteer_shifts s WHERE s.volunteer_id = v.id),
	       v.created_at, v.updated_at
	FROM event_volunteers v`

const volunteerShiftSelect = `
	SELECT sh.id, sh.event_id, sh.volunteer_id, v.name, v.role,
	       sh.session_id, COALESCE(es.title, ''),
	       sh.task, sh.location, sh.starts_at, sh.ends_at, sh.notes,
	       sh.created_at, sh.updated_at
	FROM event_volunteer_shifts sh
	JOIN event_volunteers v ON v.id = sh.volunteer_id
	LEFT JOIN event_sessions es ON es.id = sh.session_id`

func scanVolunteer(row rowScanner) (models.EventVolunteer, error) {
	var v models.EventVolunteer
	err := row.Scan(
		&v.ID, &v.EventID, &v.Name, &v.Phone, &v.Email, &v.Role, &v.Status, &v.Notes,
		&v.ShiftCount, &v.CreatedAt, &v.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return v, apperr.New(apperr.KindNotFound, "Relawan tidak ditemukan.")
	}
	return v, err
}

func scanVolunteerShift(row rowScanner) (models.EventVolunteerShift, error) {
	var sh models.EventVolunteerShift
	err := row.Scan(
		&sh.ID, &sh.EventID, &sh.VolunteerID, &sh.VolunteerName, &sh.VolunteerRole,
		&sh.SessionID, &sh.SessionTitle,
		&sh.Task, &sh.Location, &sh.StartsAt, &sh.EndsAt, &sh.Notes,
		&sh.CreatedAt, &sh.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return sh, apperr.New(apperr.KindNotFound, "Jadwal giliran tidak ditemukan.")
	}
	return sh, err
}

func (r *EventRepository) verifyShiftRefsTx(ctx context.Context, tx *sql.Tx, eventID, volunteerID uuid.UUID, sessionID *uuid.UUID) error {
	var volExists uuid.UUID
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM event_volunteers WHERE id = $1 AND event_id = $2`,
		volunteerID, eventID,
	).Scan(&volExists)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.New(apperr.KindBadRequest, "Relawan tidak terdaftar pada acara ini.")
	}
	if err != nil {
		return err
	}
	if sessionID == nil || *sessionID == uuid.Nil {
		return nil
	}
	var sessExists uuid.UUID
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM event_sessions WHERE id = $1 AND event_id = $2`,
		*sessionID, eventID,
	).Scan(&sessExists)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.New(apperr.KindBadRequest, "Sesi tidak terdaftar pada acara ini.")
	}
	return err
}

func (r *EventRepository) ListVolunteers(ctx context.Context, eventID uuid.UUID) ([]models.EventVolunteer, error) {
	rows, err := r.queryContext(ctx, volunteerSelect+`
		WHERE v.event_id = $1
		ORDER BY v.name, v.id`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanVolunteer)
}

func (r *EventRepository) CreateVolunteer(ctx context.Context, eventID uuid.UUID, in models.VolunteerInput) (models.EventVolunteer, error) {
	row := r.queryRowContext(ctx, `
		INSERT INTO event_volunteers (event_id, name, phone, email, role, status, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, event_id, name, phone, email, role, status, notes, 0, created_at, updated_at`,
		eventID, in.Name, in.Phone, in.Email, in.Role, in.Status, in.Notes)
	return scanVolunteer(row)
}

func (r *EventRepository) UpdateVolunteer(ctx context.Context, eventID, volunteerID uuid.UUID, in models.VolunteerInput) (models.EventVolunteer, error) {
	row := r.queryRowContext(ctx, `
		UPDATE event_volunteers v
		SET name = $3, phone = $4, email = $5, role = $6, status = $7, notes = $8, updated_at = clock_timestamp()
		WHERE v.event_id = $1 AND v.id = $2
		RETURNING v.id, v.event_id, v.name, v.phone, v.email, v.role, v.status, v.notes,
		          (SELECT count(*) FROM event_volunteer_shifts s WHERE s.volunteer_id = v.id),
		          v.created_at, v.updated_at`,
		eventID, volunteerID, in.Name, in.Phone, in.Email, in.Role, in.Status, in.Notes)
	return scanVolunteer(row)
}

func (r *EventRepository) DeleteVolunteer(ctx context.Context, eventID, volunteerID uuid.UUID) error {
	res, err := r.execContext(ctx, `DELETE FROM event_volunteers WHERE event_id = $1 AND id = $2`, eventID, volunteerID)
	if err != nil {
		return err
	}
	return requireAffected(res, "Relawan tidak ditemukan.")
}

func (r *EventRepository) ListVolunteerShifts(ctx context.Context, eventID uuid.UUID) ([]models.EventVolunteerShift, error) {
	rows, err := r.queryContext(ctx, volunteerShiftSelect+`
		WHERE sh.event_id = $1
		ORDER BY sh.starts_at, v.name, sh.id`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanVolunteerShift)
}

func (r *EventRepository) CreateVolunteerShift(ctx context.Context, eventID uuid.UUID, in models.VolunteerShiftInput) (models.EventVolunteerShift, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.EventVolunteerShift{}, err
	}
	defer tx.Rollback()

	if err = r.verifyShiftRefsTx(ctx, tx, eventID, in.VolunteerID, in.SessionID); err != nil {
		return models.EventVolunteerShift{}, err
	}
	var id uuid.UUID
	err = tx.QueryRowContext(ctx, `
		INSERT INTO event_volunteer_shifts (event_id, volunteer_id, session_id, task, location, starts_at, ends_at, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		eventID, in.VolunteerID, in.SessionID, in.Task, in.Location, in.StartsAt, in.EndsAt, in.Notes,
	).Scan(&id)
	if err != nil {
		return models.EventVolunteerShift{}, err
	}
	row := tx.QueryRowContext(ctx, volunteerShiftSelect+` WHERE sh.id = $1 AND sh.event_id = $2`, id, eventID)
	created, err := scanVolunteerShift(row)
	if err != nil {
		return models.EventVolunteerShift{}, err
	}
	if err = tx.Commit(); err != nil {
		return models.EventVolunteerShift{}, err
	}
	return created, nil
}

func (r *EventRepository) UpdateVolunteerShift(ctx context.Context, eventID, shiftID uuid.UUID, in models.VolunteerShiftInput) (models.EventVolunteerShift, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.EventVolunteerShift{}, err
	}
	defer tx.Rollback()

	if err = r.verifyShiftRefsTx(ctx, tx, eventID, in.VolunteerID, in.SessionID); err != nil {
		return models.EventVolunteerShift{}, err
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE event_volunteer_shifts
		SET volunteer_id = $3, session_id = $4, task = $5, location = $6,
		    starts_at = $7, ends_at = $8, notes = $9, updated_at = clock_timestamp()
		WHERE event_id = $1 AND id = $2`,
		eventID, shiftID, in.VolunteerID, in.SessionID, in.Task, in.Location, in.StartsAt, in.EndsAt, in.Notes)
	if err != nil {
		return models.EventVolunteerShift{}, err
	}
	if err = requireAffected(res, "Jadwal giliran tidak ditemukan."); err != nil {
		return models.EventVolunteerShift{}, err
	}
	row := tx.QueryRowContext(ctx, volunteerShiftSelect+` WHERE sh.id = $1 AND sh.event_id = $2`, shiftID, eventID)
	updated, err := scanVolunteerShift(row)
	if err != nil {
		return models.EventVolunteerShift{}, err
	}
	if err = tx.Commit(); err != nil {
		return models.EventVolunteerShift{}, err
	}
	return updated, nil
}

func (r *EventRepository) DeleteVolunteerShift(ctx context.Context, eventID, shiftID uuid.UUID) error {
	res, err := r.execContext(ctx, `DELETE FROM event_volunteer_shifts WHERE event_id = $1 AND id = $2`, eventID, shiftID)
	if err != nil {
		return err
	}
	return requireAffected(res, "Jadwal giliran tidak ditemukan.")
}
