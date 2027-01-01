package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

const maxSlugLength = 100

func slugWithCounter(base string, counter int) string {
	if counter <= 1 {
		return base
	}
	suffix := fmt.Sprintf("-%d", counter)
	maxBase := maxSlugLength - len(suffix)
	trimmed := strings.TrimRight(base, "-")
	if len(trimmed) > maxBase {
		trimmed = strings.TrimRight(trimmed[:maxBase], "-")
	}
	return trimmed + suffix
}

func pickAvailableSlug(existing map[string]bool, base string) (string, error) {
	for i := 1; i <= 50; i++ {
		candidate := slugWithCounter(base, i)
		if !existing[candidate] {
			return candidate, nil
		}
	}
	return "", apperr.New(apperr.KindConflict, "Tidak dapat membuat slug unik untuk acara baru.")
}

func loadUsedSlugs(ctx context.Context, tx *sql.Tx, base string) (map[string]bool, error) {
	used := make(map[string]bool)
	rows, err := tx.QueryContext(ctx, "SELECT slug FROM events WHERE slug=$1 OR slug LIKE $2", base, base+"-%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			return nil, err
		}
		used[slug] = true
	}
	return used, rows.Err()
}

// CreateClones inserts one or more draft event copies atomically and grants
// the creator manager access on each created event. When exactSlug is true,
// a slug collision returns a 409 conflict instead of appending a counter.
func (r *EventRepository) CreateClones(ctx context.Context, creator uuid.UUID, clones []models.Event, exactSlug bool) ([]uuid.UUID, error) {
	if len(clones) == 0 {
		return nil, apperr.New(apperr.KindBadRequest, "Tidak ada jadwal acara yang dibuat.")
	}
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	reserved := make(map[string]bool, len(clones))
	ids := make([]uuid.UUID, 0, len(clones))

	for _, e := range clones {
		slug, err := resolveCloneSlug(ctx, tx, e.Slug, exactSlug, reserved)
		if err != nil {
			return nil, err
		}
		reserved[slug] = true

		id, err := insertDraftClone(ctx, tx, e, slug)
		if err != nil {
			return nil, err
		}
		if len(e.Sessions) > 0 {
			if _, err := insertEventSessionsTx(ctx, tx, id, e.Sessions); err != nil {
				return nil, err
			}
		}
		if len(e.FormFields) > 0 {
			if _, err := insertFormFieldsTx(ctx, tx, id, e.FormFields); err != nil {
				return nil, err
			}
		}
		if err := grantCloneManager(ctx, tx, id, creator); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return ids, nil
}

func resolveCloneSlug(ctx context.Context, tx *sql.Tx, baseSlug string, exactSlug bool, reserved map[string]bool) (string, error) {
	if exactSlug {
		return baseSlug, nil
	}
	existing, err := loadUsedSlugs(ctx, tx, baseSlug)
	if err != nil {
		return "", err
	}
	for s := range reserved {
		existing[s] = true
	}
	return pickAvailableSlug(existing, baseSlug)
}

const insertDraftCloneQuery = `
		INSERT INTO events(
			slug, title, speaker, speaker_id, location, location_id, gate, starts_at, timezone,
			registration_opens_at, registration_closes_at, capacity,
			enable_area_quota, ikhwan_capacity, akhwat_capacity, ikhwan_gate, akhwat_gate,
			allow_family_registration, max_tickets_per_contact,
			waitlist_offer_hours, is_private, is_series, require_approval, allow_reentry,
			consumption_enabled, consumption_portions_per_person, consumption_field_key, consumption_note,
			status, banner_file, description_html,
			theme_color, cta_text, extra_links, ticket_holder_info,
			subtitle, organizer_name, hijri_date, end_time_label, require_phone, price
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38,$39,$40,$41)
		RETURNING id`

func draftCloneArgs(e models.Event, slug string) []any {
	maxTickets := effectiveMaxTicketsPerContact(e.AllowFamilyRegistration, e.MaxTicketsPerContact)
	offerHours := effectiveWaitlistOfferHours(e.WaitlistOfferHours)
	portionsPerPerson := effectivePortionsPerPerson(e.ConsumptionPortionsPerPerson)
	return []any{
		slug, e.Title, e.Speaker, e.SpeakerID, e.Location, e.LocationID, e.Gate, e.StartsAt, e.Timezone,
		e.RegistrationOpensAt, e.RegistrationClosesAt, e.Capacity,
		e.EnableAreaQuota, e.IkhwanCapacity, e.AkhwatCapacity, e.IkhwanGate, e.AkhwatGate,
		e.AllowFamilyRegistration, maxTickets,
		offerHours, e.IsPrivate, e.IsSeries, e.RequireApproval, e.AllowReentry,
		e.ConsumptionEnabled, portionsPerPerson, e.ConsumptionFieldKey, e.ConsumptionNote,
		models.EventStatusDraft, e.BannerFile, e.DescriptionHTML,
		e.ThemeColor, e.CTAText, jsonbEventLinks(e.ExtraLinks), e.TicketHolderInfo,
		e.Subtitle, e.OrganizerName, e.HijriDate, e.EndTimeLabel, e.RequirePhone, e.Price,
	}
}

func insertDraftClone(ctx context.Context, tx *sql.Tx, e models.Event, slug string) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRowContext(ctx, insertDraftCloneQuery, draftCloneArgs(e, slug)...).Scan(&id)
	if err == nil {
		return id, nil
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return uuid.Nil, apperr.New(apperr.KindConflict, "Slug acara sudah digunakan.")
	}
	return uuid.Nil, err
}

func grantCloneManager(ctx context.Context, tx *sql.Tx, eventID, creator uuid.UUID) error {
	if creator == uuid.Nil {
		return nil
	}
	_, err := tx.ExecContext(ctx,
		`INSERT INTO event_staff(event_id, user_id, role) VALUES ($1, $2, 'manager') ON CONFLICT (event_id, user_id) DO NOTHING`,
		eventID, creator,
	)
	return err
}
