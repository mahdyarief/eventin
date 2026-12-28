package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func writeSessionsDigest(b *strings.Builder, sessions []models.EventSession) {
	sorted := make([]models.EventSession, len(sessions))
	copy(sorted, sessions)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].SortOrder != sorted[j].SortOrder {
			return sorted[i].SortOrder < sorted[j].SortOrder
		}
		if !sorted[i].StartsAt.Equal(sorted[j].StartsAt) {
			return sorted[i].StartsAt.Before(sorted[j].StartsAt)
		}
		return sorted[i].ID.String() < sorted[j].ID.String()
	})
	for _, s := range sorted {
		capStr := ""
		if s.Capacity != nil {
			capStr = fmt.Sprintf("%d", *s.Capacity)
		}
		fmt.Fprintf(b, "session|%s|%s|%s|%s|%s|%s|%s|%s|%d\n",
			s.ID.String(),
			s.Title,
			s.StartsAt.UTC().Format(time.RFC3339Nano),
			s.EndsAt.UTC().Format(time.RFC3339Nano),
			s.Location,
			s.Speaker,
			s.Gate,
			capStr,
			s.SortOrder,
		)
	}
}

func writeFormFieldsDigest(b *strings.Builder, fields []models.EventFormField) {
	sorted := make([]models.EventFormField, len(fields))
	copy(sorted, fields)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].SortOrder != sorted[j].SortOrder {
			return sorted[i].SortOrder < sorted[j].SortOrder
		}
		return sorted[i].FieldKey < sorted[j].FieldKey
	})
	for _, f := range sorted {
		opts, _ := json.Marshal(f.Options)
		showIf, _ := json.Marshal(f.ShowIf)
		elig, _ := json.Marshal(f.Eligibility)
		fmt.Fprintf(b, "field|%s|%s|%s|%s|%t|%s|%s|%s|%s|%s|%d\n",
			f.ID.String(),
			f.FieldKey,
			f.Label,
			f.FieldType,
			f.Required,
			f.Placeholder,
			f.HelpText,
			opts,
			showIf,
			elig,
			f.SortOrder,
		)
	}
}

func computeSeriesRecurrenceHash(
	series models.EventSeries,
	source models.Event,
	req dtos.SeriesRecurrenceBody,
	clones []models.Event,
	sessions []models.EventSession,
	fields []models.EventFormField,
) string {
	var b strings.Builder
	fmt.Fprintf(&b, "series=%s|updated=%s|source=%s|freq=%s|interval=%d|count=%d|until=%s|title=%s\n",
		series.ID.String(),
		series.UpdatedAt.UTC().Format(time.RFC3339Nano),
		source.ID.String(),
		strings.ToLower(strings.TrimSpace(req.Frequency)),
		req.Interval,
		req.Count,
		strings.TrimSpace(req.Until),
		strings.TrimSpace(req.Title),
	)
	for _, clone := range clones {
		fmt.Fprintf(&b, "%s|%s\n", clone.Slug, clone.StartsAt.UTC().Format(time.RFC3339))
	}
	writeSessionsDigest(&b, sessions)
	writeFormFieldsDigest(&b, fields)
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func isEventLinkedToSeries(series models.EventSeries, eventID uuid.UUID) bool {
	for _, item := range series.Events {
		if item.EventID == eventID {
			return true
		}
	}
	return false
}

func buildSeriesRecurrencePlan(
	series models.EventSeries,
	source models.Event,
	req dtos.SeriesRecurrenceBody,
	existingSlugs map[string]bool,
	sourceSessions []models.EventSession,
	sourceFields []models.EventFormField,
) (models.SeriesRecurrencePreview, []models.Event, error) {
	recReq := recurrenceRequest{
		Frequency: req.Frequency,
		Interval:  req.Interval,
		Count:     req.Count,
		Until:     req.Until,
		Title:     req.Title,
	}
	clones, err := buildRecurringEvents(source, recReq)
	if err != nil {
		return models.SeriesRecurrencePreview{}, nil, err
	}
	loc, err := time.LoadLocation(source.Timezone)
	if err != nil {
		loc = time.UTC
	}

	seen := make(map[string]bool, len(clones))
	items := make([]models.SeriesRecurrencePreviewItem, 0, len(clones))
	hasConflicts := false
	basePos := len(series.Events)
	for i, clone := range clones {
		conflict := false
		reason := ""
		if existingSlugs[clone.Slug] {
			conflict = true
			reason = "Slug acara sudah digunakan."
		} else if seen[clone.Slug] {
			conflict = true
			reason = "Slug duplikat dalam batch."
		}
		seen[clone.Slug] = true
		if conflict {
			hasConflicts = true
		}
		items = append(items, models.SeriesRecurrencePreviewItem{
			Position:             basePos + i + 1,
			Title:                clone.Title,
			Slug:                 clone.Slug,
			StartsAt:             clone.StartsAt,
			LocalDate:            clone.StartsAt.In(loc).Format("2006-01-02"),
			Timezone:             clone.Timezone,
			RegistrationOpensAt:  clone.RegistrationOpensAt,
			RegistrationClosesAt: clone.RegistrationClosesAt,
			SessionsCount:        len(sourceSessions),
			Conflict:             conflict,
			ConflictReason:       reason,
		})
	}

	preview := models.SeriesRecurrencePreview{
		SourceEventID: source.ID,
		Frequency:     recReq.Frequency,
		Interval:      recReq.Interval,
		Count:         len(clones),
		Timezone:      source.Timezone,
		PreviewHash:   computeSeriesRecurrenceHash(series, source, req, clones, sourceSessions, sourceFields),
		HasConflicts:  hasConflicts,
		Items:         items,
	}
	return preview, clones, nil
}

func (h *seriesHandler) loadSeriesRecurrenceSource(c fiber.Ctx, seriesID, sourceID uuid.UUID) (models.EventSeries, models.Event, error) {
	if sourceID == uuid.Nil {
		return models.EventSeries{}, models.Event{}, apperr.New(apperr.KindBadRequest, "ID acara sumber wajib diisi.")
	}
	series, err := h.repo().Get(c.Context(), seriesID)
	if err != nil {
		return models.EventSeries{}, models.Event{}, err
	}
	if !isEventLinkedToSeries(series, sourceID) {
		return models.EventSeries{}, models.Event{}, apperr.New(apperr.KindBadRequest, "Acara sumber harus sudah terhubung ke seri ini.")
	}
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return models.EventSeries{}, models.Event{}, err
	}
	source, err := h.app.Repositories.Event.Managed(c.Context(), uid, sourceID)
	if err != nil {
		return models.EventSeries{}, models.Event{}, err
	}
	return series, source, nil
}

func (h *seriesHandler) PreviewRecurrences(c fiber.Ctx) error {
	seriesID, err := pathID(c, "series")
	if err != nil {
		return err
	}
	var req dtos.SeriesRecurrenceBody
	if err := readJSON(c, &req); err != nil {
		return err
	}
	series, source, err := h.loadSeriesRecurrenceSource(c, seriesID, req.SourceEventID)
	if err != nil {
		return err
	}
	sourceSessions, err := h.app.Repositories.Event.ListSessions(c.Context(), source.ID)
	if err != nil {
		return err
	}
	sourceFields, err := h.app.Repositories.Event.ListFormFields(c.Context(), source.ID)
	if err != nil {
		return err
	}
	clones, err := buildRecurringEvents(source, recurrenceRequest{
		Frequency: req.Frequency,
		Interval:  req.Interval,
		Count:     req.Count,
		Until:     req.Until,
		Title:     req.Title,
	})
	if err != nil {
		return err
	}
	slugs := make([]string, 0, len(clones))
	for _, clone := range clones {
		slugs = append(slugs, clone.Slug)
	}
	existingSlugs, err := h.repo().FindExistingSlugs(c.Context(), slugs)
	if err != nil {
		return err
	}
	preview, _, err := buildSeriesRecurrencePlan(series, source, req, existingSlugs, sourceSessions, sourceFields)
	if err != nil {
		return err
	}
	return dtos.OK(c, preview)
}

func (h *seriesHandler) CreateRecurrences(c fiber.Ctx) error {
	seriesID, err := pathID(c, "series")
	if err != nil {
		return err
	}
	var req dtos.SeriesRecurrenceBody
	if err := readJSON(c, &req); err != nil {
		return err
	}
	series, source, err := h.loadSeriesRecurrenceSource(c, seriesID, req.SourceEventID)
	if err != nil {
		return err
	}
	sourceSessions, err := h.app.Repositories.Event.ListSessions(c.Context(), source.ID)
	if err != nil {
		return err
	}
	sourceFields, err := h.app.Repositories.Event.ListFormFields(c.Context(), source.ID)
	if err != nil {
		return err
	}
	clones, err := buildRecurringEvents(source, recurrenceRequest{
		Frequency: req.Frequency,
		Interval:  req.Interval,
		Count:     req.Count,
		Until:     req.Until,
		Title:     req.Title,
	})
	if err != nil {
		return err
	}
	slugs := make([]string, 0, len(clones))
	for _, clone := range clones {
		slugs = append(slugs, clone.Slug)
	}
	existingSlugs, err := h.repo().FindExistingSlugs(c.Context(), slugs)
	if err != nil {
		return err
	}
	preview, clones, err := buildSeriesRecurrencePlan(series, source, req, existingSlugs, sourceSessions, sourceFields)
	if err != nil {
		return err
	}
	if req.PreviewHash != "" && req.PreviewHash != preview.PreviewHash {
		return apperr.New(apperr.KindConflict, "Pratinjau jadwal sudah kedaluwarsa. Muat ulang pratinjau lalu simpan kembali.")
	}
	if preview.HasConflicts {
		return apperr.New(apperr.KindConflict, "Terdapat konflik slug pada jadwal yang diusulkan. Seluruh batch dibatalkan.")
	}
	for i := range clones {
		clones[i].IsSeries = true
		clones[i].Sessions = shiftEventSessions(sourceSessions, clones[i].StartsAt.Sub(source.StartsAt))
		clones[i].FormFields = cloneFormFields(sourceFields)
	}
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return err
	}
	ids, items, err := h.repo().CreateSeriesRecurrences(c.Context(), seriesID, uid, clones, &series.UpdatedAt)
	if err != nil {
		return err
	}
	return dtos.Created(c, models.SeriesRecurrenceResult{
		CreatedEventIDs: ids,
		Items:           items,
	}, fmt.Sprintf("%d jadwal berulang berhasil dibuat sebagai draf.", len(ids)))
}
