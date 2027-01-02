package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/ticketcrypto"
	"eventin/internal/models"
)

type EventRepository struct {
	BaseRepository
	ticketCipher *ticketcrypto.Cipher
}

// activeWaitlistOfferCondition is the single SQL predicate for seats currently
// reserved by unexpired waitlist offers across events, public series, and monitor.
const activeWaitlistOfferCondition = `w.status = 'offered' AND w.offer_expires_at > now()`

const eventColumns = `
 e.id, e.slug, e.title, e.speaker, e.speaker_id, e.location, e.location_id,
 COALESCE((SELECT l.maps_url FROM locations l WHERE l.id=e.location_id AND l.deleted_at IS NULL), ''),
 e.gate, e.starts_at, e.timezone,
 e.registration_opens_at, e.registration_closes_at, e.capacity,
 e.enable_area_quota, e.ikhwan_capacity, e.akhwat_capacity, e.ikhwan_gate, e.akhwat_gate,
 e.allow_family_registration, e.max_tickets_per_contact, e.waitlist_offer_hours,
 e.is_private, e.is_series, e.require_approval, e.allow_reentry,
 e.consumption_enabled, e.consumption_portions_per_person, e.consumption_field_key, e.consumption_note,
 e.status,
 e.cancelled_at, e.cancel_reason, e.archived_at, e.banner_file, e.description_html,
 e.theme_color, e.cta_text, e.extra_links, e.ticket_holder_info,
 e.subtitle, e.organizer_name, e.hijri_date, e.end_time_label, e.require_phone, e.price,
 (SELECT count(*) FROM registrations r WHERE r.event_id=e.id AND r.approval_status='approved' AND r.cancelled_at IS NULL),
 (SELECT count(*) FROM registrations r WHERE r.event_id=e.id AND r.area='ikhwan' AND r.approval_status='approved' AND r.cancelled_at IS NULL),
 (SELECT count(*) FROM registrations r WHERE r.event_id=e.id AND r.area='akhwat' AND r.approval_status='approved' AND r.cancelled_at IS NULL),
 (SELECT count(*) FROM waitlist_entries w WHERE w.event_id=e.id AND ` + activeWaitlistOfferCondition + `),
 (SELECT count(*) FROM waitlist_entries w WHERE w.event_id=e.id AND w.status='waiting'),
 (SELECT count(*) FROM registrations r WHERE r.event_id=e.id AND r.approval_status='pending' AND r.cancelled_at IS NULL),
 (SELECT count(*) FROM registrations r JOIN tickets t ON t.registration_id=r.id
  JOIN checkins c ON c.ticket_id=t.id AND c.status='checked_in' WHERE r.event_id=e.id),
 COALESCE((SELECT sum(pv.view_count) FROM event_page_views pv WHERE pv.event_id=e.id), 0),
 e.xmin::text`

const publicEvents = `SELECT ` + eventColumns + `, '' FROM events e WHERE e.status IN ('published','closed','cancelled')`

// managedEvents takes the user ($1) and whether the user reaches every event
// ($2, global events.view); otherwise only events the user staffs match. The
// last column is the user's event_staff role, or ” when unassigned.
const managedEvents = `SELECT ` + eventColumns + `, COALESCE(s.role, '')
 FROM events e
 LEFT JOIN event_staff s ON s.event_id=e.id AND s.user_id=$1
 WHERE ($2::boolean OR s.role IS NOT NULL)`

func eventFields(e *models.Event) []any {
	return []any{&e.ID, &e.Slug, &e.Title, &e.Speaker, &e.SpeakerID, &e.Location, &e.LocationID, &e.LocationMapsURL, &e.Gate, &e.StartsAt, &e.Timezone,
		&e.RegistrationOpensAt, &e.RegistrationClosesAt, &e.Capacity,
		&e.EnableAreaQuota, &e.IkhwanCapacity, &e.AkhwatCapacity, &e.IkhwanGate, &e.AkhwatGate,
		&e.AllowFamilyRegistration, &e.MaxTicketsPerContact, &e.WaitlistOfferHours, &e.IsPrivate, &e.IsSeries, &e.RequireApproval, &e.AllowReentry,
		&e.ConsumptionEnabled, &e.ConsumptionPortionsPerPerson, &e.ConsumptionFieldKey, &e.ConsumptionNote,
		&e.Status,
		&e.CancelledAt, &e.CancelReason, &e.ArchivedAt, &e.BannerFile, &e.DescriptionHTML,
		&e.ThemeColor, &e.CTAText, (*jsonbEventLinks)(&e.ExtraLinks), &e.TicketHolderInfo,
		&e.Subtitle, &e.OrganizerName, &e.HijriDate, &e.EndTimeLabel, &e.RequirePhone, &e.Price,
		&e.Registered, &e.IkhwanRegistered, &e.AkhwatRegistered, &e.WaitlistOffered, &e.WaitlistWaiting, &e.PendingApprovals, &e.CheckedIn, &e.PageViews, &e.Version, &e.Role}
}

func scanEvent(row rowScanner) (models.Event, error) {
	var e models.Event
	return e, eventScanError(row.Scan(eventFields(&e)...))
}

func eventScanError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.New(apperr.KindNotFound, "Acara tidak ditemukan.")
	}
	return err
}

// List returns the public agenda when user is uuid.Nil, else the events the
// user manages (see managedEvents).
func (r *EventRepository) List(ctx context.Context, user uuid.UUID, allEvents bool) ([]models.Event, error) {
	const order = " ORDER BY e.starts_at, e.id"
	if user == uuid.Nil {
		rows, err := r.queryContext(ctx, publicAgendaEventsWithSeries+order)
		if err != nil {
			return nil, err
		}
		return collectRows(rows, scanPublicEvent)
	}
	rows, err := r.queryContext(ctx, managedEvents+order, user, allEvents)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanEvent)
}

func (r *EventRepository) Public(ctx context.Context, slug string) (models.Event, error) {
	e, err := scanPublicEvent(r.queryRowContext(ctx, publicEventsWithSeries+" AND e.slug=$1", slug))
	if err != nil {
		return e, err
	}
	sessions, err := r.ListSessions(ctx, e.ID)
	if err != nil {
		return e, err
	}
	formFields, err := r.ListFormFields(ctx, e.ID)
	if err != nil {
		return e, err
	}
	e.Sessions = sessions
	e.FormFields = formFields
	return e, nil
}

func (r *EventRepository) Managed(ctx context.Context, user, id uuid.UUID, allEvents bool) (models.Event, error) {
	event, err := scanEvent(r.queryRowContext(ctx, managedEvents+" AND e.id=$3", user, allEvents, id))
	if status, _ := apperr.From(err); status == 404 {
		return event, apperr.ErrForbidden
	}
	return event, err
}

func validateEventUpdate(currentStatus, nextStatus, currentSlug, nextSlug string, registered, nextCapacity int) error {
	if currentStatus == models.EventStatusArchived && nextStatus != models.EventStatusArchived {
		return apperr.New(apperr.KindConflict, "Acara yang sudah diarsipkan tidak dapat diaktifkan kembali.")
	}
	if currentStatus != nextStatus && (nextStatus == models.EventStatusCancelled || nextStatus == models.EventStatusArchived) {
		return apperr.New(apperr.KindBadRequest, "Gunakan aksi pembatalan atau arsip acara.")
	}
	if registered > 0 && (currentSlug != nextSlug || nextStatus == models.EventStatusDraft) {
		return apperr.New(apperr.KindConflict, "Acara dengan peserta terdaftar harus tetap terbit dengan slug semula.")
	}
	if nextCapacity < registered {
		return apperr.New(apperr.KindConflict, "Kuota lebih kecil dari jumlah peserta terdaftar.")
	}
	return nil
}

func validateEventSeriesFlag(currentIsSeries, nextIsSeries, linkedInSeries bool) error {
	if currentIsSeries && !nextIsSeries && linkedInSeries {
		return apperr.New(apperr.KindConflict, "Acara masih tertaut dalam seri kajian. Lepas acara dari daftar pertemuan seri terlebih dahulu sebelum menonaktifkan opsi kajian berseri.")
	}
	return nil
}

func (r *EventRepository) Save(ctx context.Context, e models.Event, w EventWrite) (uuid.UUID, error) {
	maxTickets := effectiveMaxTicketsPerContact(e.AllowFamilyRegistration, e.MaxTicketsPerContact)
	offerHours := effectiveWaitlistOfferHours(e.WaitlistOfferHours)
	portionsPerPerson := effectivePortionsPerPerson(e.ConsumptionPortionsPerPerson)
	args := []any{e.Slug, e.Title, e.Speaker, e.SpeakerID, e.Location, e.LocationID, e.Gate, e.StartsAt, e.Timezone, e.RegistrationOpensAt, e.RegistrationClosesAt, e.Capacity, e.EnableAreaQuota, e.IkhwanCapacity, e.AkhwatCapacity, e.IkhwanGate, e.AkhwatGate, e.AllowFamilyRegistration, maxTickets, offerHours, e.IsPrivate, e.IsSeries, e.RequireApproval, e.AllowReentry, e.ConsumptionEnabled, portionsPerPerson, e.ConsumptionFieldKey, e.ConsumptionNote, e.Status, e.DescriptionHTML, e.ThemeColor, e.CTAText, jsonbEventLinks(e.ExtraLinks), e.TicketHolderInfo, e.Subtitle, e.OrganizerName, e.HijriDate, e.EndTimeLabel, e.RequirePhone, e.Price}
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback()

	query := `INSERT INTO events(slug,title,speaker,speaker_id,location,location_id,gate,starts_at,timezone,registration_opens_at,registration_closes_at,capacity,enable_area_quota,ikhwan_capacity,akhwat_capacity,ikhwan_gate,akhwat_gate,allow_family_registration,max_tickets_per_contact,waitlist_offer_hours,is_private,is_series,require_approval,allow_reentry,consumption_enabled,consumption_portions_per_person,consumption_field_key,consumption_note,status,description_html,theme_color,cta_text,extra_links,ticket_holder_info,subtitle,organizer_name,hijri_date,end_time_label,require_phone,price)
        VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38,$39,$40) RETURNING id`
	if e.ID != uuid.Nil {
		// Registration also locks this row before checking capacity.
		var slug, currentStatus, version string
		var currentIsSeries bool
		if err = tx.QueryRowContext(ctx, "SELECT slug,status,is_series,xmin::text FROM events WHERE id=$1 FOR UPDATE", e.ID).Scan(&slug, &currentStatus, &currentIsSeries, &version); err != nil {
			return uuid.Nil, translateNotFound("events", err)
		}
		if err = w.check(currentStatus, version); err != nil {
			return uuid.Nil, err
		}
		var registered int
		if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM registrations WHERE event_id=$1", e.ID).Scan(&registered); err != nil {
			return uuid.Nil, err
		}
		if err = validateEventUpdate(currentStatus, e.Status, slug, e.Slug, registered, e.Capacity); err != nil {
			return uuid.Nil, err
		}
		if currentIsSeries && !e.IsSeries {
			var linkedInSeries bool
			if err = tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM event_series_items WHERE event_id=$1)", e.ID).Scan(&linkedInSeries); err != nil {
				return uuid.Nil, err
			}
			if err = validateEventSeriesFlag(currentIsSeries, e.IsSeries, linkedInSeries); err != nil {
				return uuid.Nil, err
			}
		}
		args = append(args, e.ID)
		query = `UPDATE events SET slug=$1,title=$2,speaker=$3,speaker_id=$4,location=$5,location_id=$6,gate=$7,starts_at=$8,timezone=$9,
            registration_opens_at=$10,registration_closes_at=$11,capacity=$12,enable_area_quota=$13,ikhwan_capacity=$14,akhwat_capacity=$15,ikhwan_gate=$16,akhwat_gate=$17,allow_family_registration=$18,max_tickets_per_contact=$19,waitlist_offer_hours=$20,is_private=$21,is_series=$22,require_approval=$23,allow_reentry=$24,consumption_enabled=$25,consumption_portions_per_person=$26,consumption_field_key=$27,consumption_note=$28,status=$29,description_html=$30,
            theme_color=$31,cta_text=$32,extra_links=$33,ticket_holder_info=$34,
            subtitle=$35,organizer_name=$36,hijri_date=$37,end_time_label=$38,require_phone=$39,price=$40 WHERE id=$41 RETURNING id`
	}
	before, err := w.snapshot(ctx, tx, e.ID)
	if err != nil {
		return uuid.Nil, err
	}
	if err = tx.QueryRowContext(ctx, query, args...).Scan(&e.ID); err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			return uuid.Nil, apperr.New(apperr.KindConflict, "Slug acara sudah digunakan.")
		}
		return uuid.Nil, err
	}
	if err = w.record(ctx, tx, e.ID, before); err != nil {
		return uuid.Nil, err
	}
	return e.ID, tx.Commit()
}

func canCancelEvent(status string) error {
	switch status {
	case models.EventStatusPublished, models.EventStatusClosed:
		return nil
	case models.EventStatusCancelled:
		return apperr.New(apperr.KindConflict, "Acara sudah dibatalkan.")
	case models.EventStatusArchived:
		return apperr.New(apperr.KindConflict, "Acara yang sudah diarsipkan tidak dapat dibatalkan.")
	default:
		return apperr.New(apperr.KindConflict, "Acara draf tidak perlu dibatalkan. Hapus jika belum memiliki peserta.")
	}
}

func canArchiveEvent(status string) error {
	switch status {
	case models.EventStatusPublished, models.EventStatusClosed, models.EventStatusCancelled:
		return nil
	case models.EventStatusArchived:
		return apperr.New(apperr.KindConflict, "Acara sudah diarsipkan.")
	default:
		return apperr.New(apperr.KindConflict, "Acara draf tidak dapat diarsipkan.")
	}
}

func canDeleteDraftEvent(status string, registered int) error {
	if status != models.EventStatusDraft {
		return apperr.New(apperr.KindConflict, "Hanya acara draf tanpa peserta yang dapat dihapus.")
	}
	if registered > 0 {
		return apperr.New(apperr.KindConflict, "Acara yang sudah memiliki peserta tidak dapat dihapus.")
	}
	return nil
}

func (r *EventRepository) Cancel(ctx context.Context, id uuid.UUID, reason string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var status string
	if err = tx.QueryRowContext(ctx, "SELECT status FROM events WHERE id=$1 FOR UPDATE", id).Scan(&status); err != nil {
		return translateNotFound("events", err)
	}
	if err = canCancelEvent(status); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx,
		`UPDATE events SET status=$2, cancelled_at=now(), cancel_reason=$3 WHERE id=$1`,
		id, models.EventStatusCancelled, reason,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *EventRepository) Archive(ctx context.Context, id uuid.UUID) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var status string
	if err = tx.QueryRowContext(ctx, "SELECT status FROM events WHERE id=$1 FOR UPDATE", id).Scan(&status); err != nil {
		return translateNotFound("events", err)
	}
	if err = canArchiveEvent(status); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx,
		`UPDATE events SET status=$2, archived_at=now() WHERE id=$1`,
		id, models.EventStatusArchived,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *EventRepository) SetBanner(ctx context.Context, id uuid.UUID, filename string, w EventWrite) (string, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var previous, status string
	if err = tx.QueryRowContext(ctx, "SELECT banner_file,status FROM events WHERE id=$1 FOR UPDATE", id).Scan(&previous, &status); err != nil {
		return "", translateNotFound("events", err)
	}
	if err = w.CheckStatus(status); err != nil {
		return "", err
	}
	before, err := w.snapshot(ctx, tx, id)
	if err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE events SET banner_file=$2 WHERE id=$1", id, filename); err != nil {
		return "", err
	}
	if err = w.record(ctx, tx, id, before); err != nil {
		return "", err
	}
	return previous, tx.Commit()
}

func (r *EventRepository) DeleteDraft(ctx context.Context, id uuid.UUID) (string, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var status, bannerFile string
	if err = tx.QueryRowContext(ctx, "SELECT status, banner_file FROM events WHERE id=$1 FOR UPDATE", id).Scan(&status, &bannerFile); err != nil {
		return "", translateNotFound("events", err)
	}
	var registered int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM registrations WHERE event_id=$1", id).Scan(&registered); err != nil {
		return "", err
	}
	if err = canDeleteDraftEvent(status, registered); err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM events WHERE id=$1", id); err != nil {
		return "", err
	}
	return bannerFile, tx.Commit()
}
