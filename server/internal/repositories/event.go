package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type EventRepository struct{ BaseRepository }

const eventColumns = `
 e.id, e.slug, e.title, e.speaker, e.location, e.gate, e.starts_at, e.timezone,
 e.registration_opens_at, e.registration_closes_at, e.capacity, e.status,
 (SELECT count(*) FROM registrations r WHERE r.event_id=e.id),
 (SELECT count(*) FROM registrations r JOIN tickets t ON t.registration_id=r.id
  JOIN checkins c ON c.ticket_id=t.id WHERE r.event_id=e.id)`

const publicEvents = `SELECT ` + eventColumns + `, '' FROM events e WHERE e.status <> 'draft'`
const managedEvents = `SELECT ` + eventColumns + `, CASE WHEN u.role='super_user' THEN 'manager' ELSE s.role END
 FROM events e JOIN users u ON u.id=$1
 LEFT JOIN event_staff s ON s.event_id=e.id AND s.user_id=u.id
 WHERE (u.role='super_user' OR s.role IS NOT NULL)`

func eventFields(e *models.Event) []any {
	return []any{&e.ID, &e.Slug, &e.Title, &e.Speaker, &e.Location, &e.Gate, &e.StartsAt, &e.Timezone,
		&e.RegistrationOpensAt, &e.RegistrationClosesAt, &e.Capacity, &e.Status, &e.Registered, &e.CheckedIn, &e.Role}
}

func scanEvent(row rowScanner) (models.Event, error) {
	var e models.Event
	err := row.Scan(eventFields(&e)...)
	if errors.Is(err, sql.ErrNoRows) {
		return e, apperr.New(apperr.KindNotFound, "Acara tidak ditemukan.")
	}
	return e, err
}

func (r *EventRepository) List(ctx context.Context, user uuid.UUID) ([]models.Event, error) {
	query := publicEvents
	var args []any
	if user != uuid.Nil {
		query = managedEvents
		args = append(args, user)
	}
	rows, err := r.queryContext(ctx, query+" ORDER BY e.starts_at, e.id", args...)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanEvent)
}

func (r *EventRepository) Public(ctx context.Context, slug string) (models.Event, error) {
	return scanEvent(r.queryRowContext(ctx, publicEvents+" AND e.slug=$1", slug))
}

func (r *EventRepository) Managed(ctx context.Context, user, id uuid.UUID) (models.Event, error) {
	event, err := scanEvent(r.queryRowContext(ctx, managedEvents+" AND e.id=$2", user, id))
	if status, _ := apperr.From(err); status == 404 {
		return event, apperr.ErrForbidden
	}
	return event, err
}

func (r *EventRepository) Save(ctx context.Context, e models.Event) (uuid.UUID, error) {
	args := []any{e.Slug, e.Title, e.Speaker, e.Location, e.Gate, e.StartsAt, e.Timezone, e.RegistrationOpensAt, e.RegistrationClosesAt, e.Capacity, e.Status}
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback()

	query := `INSERT INTO events(slug,title,speaker,location,gate,starts_at,timezone,registration_opens_at,registration_closes_at,capacity,status)
        VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`
	if e.ID != uuid.Nil {
		// Registration also locks this row before checking capacity.
		var slug string
		if err = tx.QueryRowContext(ctx, "SELECT slug FROM events WHERE id=$1 FOR UPDATE", e.ID).Scan(&slug); err != nil {
			return uuid.Nil, err
		}
		var registered int
		if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM registrations WHERE event_id=$1", e.ID).Scan(&registered); err != nil {
			return uuid.Nil, err
		}
		if registered > 0 && (slug != e.Slug || e.Status == "draft") {
			return uuid.Nil, apperr.New(apperr.KindConflict, "Acara dengan peserta terdaftar harus tetap terbit dengan slug semula.")
		}
		if e.Capacity < registered {
			return uuid.Nil, apperr.New(apperr.KindConflict, "Kuota lebih kecil dari jumlah peserta terdaftar.")
		}
		args = append(args, e.ID)
		query = `UPDATE events SET slug=$1,title=$2,speaker=$3,location=$4,gate=$5,starts_at=$6,timezone=$7,
            registration_opens_at=$8,registration_closes_at=$9,capacity=$10,status=$11 WHERE id=$12 RETURNING id`
	}
	if err = tx.QueryRowContext(ctx, query, args...).Scan(&e.ID); err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			return uuid.Nil, apperr.New(apperr.KindConflict, "Slug acara sudah digunakan.")
		}
		return uuid.Nil, err
	}
	return e.ID, tx.Commit()
}

func (r *EventRepository) Assign(ctx context.Context, id uuid.UUID, email, role string) error {
	res, err := r.execContext(ctx, `INSERT INTO event_staff(event_id,user_id,role)
        SELECT $1,u.id,$3 FROM users u JOIN authula.users a ON a.id=u.id
        WHERE lower(trim(a.email))=$2 AND a.email_verified
          AND NOT EXISTS (SELECT 1 FROM authula.users other WHERE other.id<>a.id
              AND other.email_verified AND lower(trim(other.email))=$2)
        ON CONFLICT(event_id,user_id) DO UPDATE SET role=excluded.role`, id, email, role)
	if err != nil {
		return err
	}
	return requireAffected(res, "Akun panitia belum terdaftar.")
}

func (r *EventRepository) Attendees(ctx context.Context, id uuid.UUID) ([]models.Attendee, error) {
	rows, err := r.queryContext(ctx, `SELECT r.name,r.email,r.phone,c.checked_at,coalesce(c.gate,'')
        FROM registrations r JOIN tickets t ON t.registration_id=r.id
        LEFT JOIN checkins c ON c.ticket_id=t.id
        WHERE r.event_id=$1 ORDER BY r.created_at, r.id`, id)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (models.Attendee, error) {
		var a models.Attendee
		err := row.Scan(&a.Name, &a.Email, &a.Phone, &a.CheckedAt, &a.Gate)
		return a, err
	})
}
