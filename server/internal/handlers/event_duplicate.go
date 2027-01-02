package handlers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/eventcustom"
	"eventin/internal/lib/permission"
	"eventin/internal/lib/sanitize"
	"eventin/internal/models"
)

const (
	maxRecurrenceCount    = 24
	maxRecurrenceInterval = 12
	maxEventSlugLength    = 100
	maxEventTitleLength   = 250
	duplicateTitleSuffix  = " (Salinan)"
	duplicateSlugSuffix   = "-salinan"
)

type duplicateEventRequest struct {
	Title                string     `json:"title"`
	Slug                 string     `json:"slug"`
	StartsAt             *time.Time `json:"starts_at"`
	RegistrationOpensAt  *time.Time `json:"registration_opens_at"`
	RegistrationClosesAt *time.Time `json:"registration_closes_at"`
}

type recurrenceRequest struct {
	Frequency string `json:"frequency"`
	Interval  int    `json:"interval"`
	Count     int    `json:"count"`
	Until     string `json:"until"`
	Title     string `json:"title"`
}

func formatSlugWithSuffix(base, suffix string) string {
	maxBase := maxEventSlugLength - len(suffix)
	trimmed := strings.TrimRight(base, "-")
	if len(trimmed) > maxBase {
		trimmed = strings.TrimRight(trimmed[:maxBase], "-")
	}
	if trimmed == "" {
		return strings.TrimLeft(suffix, "-")
	}
	return trimmed + suffix
}

func truncateTitle(raw string, maxBytes int) string {
	if len(raw) <= maxBytes {
		return raw
	}
	runes := []rune(raw)
	for len(string(runes)) > maxBytes {
		runes = runes[:len(runes)-1]
	}
	return strings.TrimSpace(string(runes))
}

func defaultDuplicateTitle(sourceTitle string) string {
	base := truncateTitle(strings.TrimSpace(sourceTitle), maxEventTitleLength-len(duplicateTitleSuffix))
	return base + duplicateTitleSuffix
}

func cloneEventBase(source models.Event) models.Event {
	return models.Event{
		Title:         strings.TrimSpace(source.Title),
		Subtitle:      source.Subtitle,
		OrganizerName: source.OrganizerName,
		EndTimeLabel:  source.EndTimeLabel,
		// HijriDate is left empty: it belongs to the source date only.
		RequirePhone:       source.RequirePhone,
		Price:              source.Price,
		Speaker:            source.Speaker,
		Location:           strings.TrimSpace(source.Location),
		Gate:               source.Gate,
		Timezone:           source.Timezone,
		Capacity:           source.Capacity,
		WaitlistOfferHours: source.WaitlistOfferHours,
		IsPrivate:          source.IsPrivate,
		IsSeries:           source.IsSeries,
		RequireApproval:    source.RequireApproval,
		AllowReentry:       source.AllowReentry,
		Status:             models.EventStatusDraft,
		DescriptionHTML:    sanitize.HTML(source.DescriptionHTML),
		ThemeColor:         eventcustom.UsableThemeColor(source.ThemeColor),
		CTAText:            source.CTAText,
		ExtraLinks:         cloneEventLinks(source.ExtraLinks),
		TicketHolderInfo:   source.TicketHolderInfo,
	}
}

func buildDuplicateEvent(source models.Event, req duplicateEventRequest) (models.Event, bool, error) {
	clone := cloneEventBase(source)

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = defaultDuplicateTitle(source.Title)
	}
	if len(title) > maxEventTitleLength {
		return models.Event{}, false, apperr.New(apperr.KindBadRequest, "Judul acara maksimal 250 karakter.")
	}
	clone.Title = title

	exactSlug := strings.TrimSpace(req.Slug) != ""
	slug := strings.TrimSpace(req.Slug)
	if !exactSlug {
		slug = formatSlugWithSuffix(source.Slug, duplicateSlugSuffix)
	}
	if len(slug) > maxEventSlugLength || !eventSlug.MatchString(slug) {
		return models.Event{}, false, apperr.New(apperr.KindBadRequest, "Slug harus menggunakan huruf kecil, angka dan tanda hubung.")
	}
	clone.Slug = slug

	startsAt := source.StartsAt
	if req.StartsAt != nil {
		startsAt = *req.StartsAt
	}
	shift := startsAt.Sub(source.StartsAt)

	opensAt := source.RegistrationOpensAt.Add(shift)
	if req.RegistrationOpensAt != nil {
		opensAt = *req.RegistrationOpensAt
	}
	closesAt := source.RegistrationClosesAt.Add(shift)
	if req.RegistrationClosesAt != nil {
		closesAt = *req.RegistrationClosesAt
	}

	clone.StartsAt = startsAt
	clone.RegistrationOpensAt = opensAt
	clone.RegistrationClosesAt = closesAt
	if err := validateEvent(&clone); err != nil {
		return models.Event{}, false, err
	}
	return clone, exactSlug, nil
}

func addMonthsClamped(t time.Time, months int) time.Time {
	year, month, day := t.Date()
	hour, min, sec := t.Clock()
	target := time.Date(year, month+time.Month(months), 1, hour, min, sec, t.Nanosecond(), t.Location())
	lastDay := time.Date(target.Year(), target.Month()+1, 0, 0, 0, 0, 0, t.Location()).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(target.Year(), target.Month(), day, hour, min, sec, t.Nanosecond(), t.Location())
}

func nextOccurrenceStart(base time.Time, frequency string, interval, step int) time.Time {
	if frequency == "monthly" {
		return addMonthsClamped(base, interval*step)
	}
	return base.AddDate(0, 0, 7*interval*step)
}

func validateRecurrenceRequest(source models.Event, req *recurrenceRequest) (*time.Location, time.Time, error) {
	req.Frequency = strings.ToLower(strings.TrimSpace(req.Frequency))
	if req.Frequency != "weekly" && req.Frequency != "monthly" {
		return nil, time.Time{}, apperr.New(apperr.KindBadRequest, "Frekuensi jadwal hanya mendukung mingguan atau bulanan.")
	}
	if req.Interval == 0 {
		req.Interval = 1
	}
	if req.Interval < 1 || req.Interval > maxRecurrenceInterval {
		return nil, time.Time{}, apperr.New(apperr.KindBadRequest, "Interval perulangan harus antara 1 sampai 12.")
	}
	req.Until = strings.TrimSpace(req.Until)
	hasCount := req.Count > 0
	hasUntil := req.Until != ""
	if hasCount && hasUntil {
		return nil, time.Time{}, apperr.New(apperr.KindBadRequest, "Pilih jumlah pertemuan atau tanggal akhir, tidak keduanya.")
	}
	if !hasCount && !hasUntil {
		return nil, time.Time{}, apperr.New(apperr.KindBadRequest, "Tentukan jumlah pertemuan atau tanggal akhir jadwal.")
	}
	if req.Count < 0 || req.Count > maxRecurrenceCount {
		return nil, time.Time{}, apperr.New(apperr.KindBadRequest, "Jumlah pertemuan maksimal %d per pembuatan.", maxRecurrenceCount)
	}
	loc, err := time.LoadLocation(source.Timezone)
	if err != nil || source.Timezone == "" || source.Timezone == "Local" {
		return nil, time.Time{}, apperr.New(apperr.KindBadRequest, "Zona waktu acara sumber tidak valid.")
	}
	if !hasUntil {
		return loc, time.Time{}, nil
	}
	untilDate, err := time.ParseInLocation("2006-01-02", req.Until, loc)
	if err != nil {
		return nil, time.Time{}, apperr.New(apperr.KindBadRequest, "Format tanggal akhir tidak valid. Gunakan YYYY-MM-DD.")
	}
	untilEnd := time.Date(untilDate.Year(), untilDate.Month(), untilDate.Day(), 23, 59, 59, 999999999, loc)
	if !untilEnd.After(source.StartsAt.In(loc)) {
		return nil, time.Time{}, apperr.New(apperr.KindBadRequest, "Tanggal akhir harus setelah jadwal acara sumber.")
	}
	return loc, untilEnd, nil
}

func buildRecurringEvents(source models.Event, req recurrenceRequest) ([]models.Event, error) {
	loc, untilEnd, err := validateRecurrenceRequest(source, &req)
	if err != nil {
		return nil, err
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = strings.TrimSpace(source.Title)
	}
	if len(title) > maxEventTitleLength {
		return nil, apperr.New(apperr.KindBadRequest, "Judul acara maksimal 250 karakter.")
	}

	baseLocal := source.StartsAt.In(loc)
	starts := make([]time.Time, 0, maxRecurrenceCount)
	for step := 1; step <= maxRecurrenceCount+1; step++ {
		next := nextOccurrenceStart(baseLocal, req.Frequency, req.Interval, step)
		if req.Count > 0 && len(starts) >= req.Count {
			break
		}
		if !untilEnd.IsZero() && next.After(untilEnd) {
			break
		}
		if len(starts) >= maxRecurrenceCount {
			return nil, apperr.New(apperr.KindBadRequest, "Rentang tanggal menghasilkan lebih dari %d pertemuan. Perpendek tanggal akhir.", maxRecurrenceCount)
		}
		starts = append(starts, next)
	}
	if len(starts) == 0 {
		return nil, apperr.New(apperr.KindBadRequest, "Tidak ada jadwal baru dalam rentang tanggal yang dipilih.")
	}

	clones := make([]models.Event, 0, len(starts))
	for _, nextStart := range starts {
		shift := nextStart.Sub(source.StartsAt)
		clone := cloneEventBase(source)
		clone.Title = title
		clone.Slug = formatSlugWithSuffix(source.Slug, "-"+nextStart.Format("2006-01-02"))
		clone.StartsAt = nextStart.UTC()
		clone.RegistrationOpensAt = source.RegistrationOpensAt.Add(shift).UTC()
		clone.RegistrationClosesAt = source.RegistrationClosesAt.Add(shift).UTC()
		if err := validateEvent(&clone); err != nil {
			return nil, err
		}
		clones = append(clones, clone)
	}
	return clones, nil
}

func (h *EventHandler) copyBannerFile(sourceBanner string) (string, error) {
	if sourceBanner == "" || !eventcustom.BannerFilenamePattern.MatchString(sourceBanner) {
		return "", nil
	}
	dir := h.bannerDir()
	raw, err := os.ReadFile(filepath.Join(dir, sourceBanner))
	if err != nil {
		// Ignore missing banner file on disk so duplication still succeeds.
		return "", nil
	}
	filename := uuid.NewString() + strings.ToLower(filepath.Ext(sourceBanner))
	if err := writeImageFile(dir, filename, raw); err != nil {
		return "", err
	}
	return filename, nil
}

func (h *EventHandler) assignBannerCopies(sourceBanner string, clones []models.Event) ([]string, error) {
	createdFiles := make([]string, 0, len(clones))
	for i := range clones {
		filename, err := h.copyBannerFile(sourceBanner)
		if err != nil {
			for _, f := range createdFiles {
				removeBannerFile(h.bannerDir(), f)
			}
			return nil, err
		}
		if filename != "" {
			clones[i].BannerFile = filename
			createdFiles = append(createdFiles, filename)
		}
	}
	return createdFiles, nil
}

func (h *EventHandler) cleanupBannerCopies(files []string) {
	dir := h.bannerDir()
	for _, f := range files {
		removeBannerFile(dir, f)
	}
}

func (h *EventHandler) Duplicate(c fiber.Ctx) error {
	source, err := h.authorizeEvent(c, permission.EventsCreate)
	if err != nil {
		return err
	}
	var req duplicateEventRequest
	if len(strings.TrimSpace(string(c.Body()))) > 0 {
		if err = readJSON(c, &req); err != nil {
			return err
		}
	}
	clone, exactSlug, err := buildDuplicateEvent(source, req)
	if err != nil {
		return err
	}
	sourceSessions, err := h.repo().ListSessions(c.Context(), source.ID)
	if err != nil {
		return err
	}
	sourceFields, err := h.repo().ListFormFields(c.Context(), source.ID)
	if err != nil {
		return err
	}
	clone.Sessions, err = shiftEventSessions(sourceSessions, clone.StartsAt.Sub(source.StartsAt))
	if err != nil {
		return err
	}
	clone.FormFields = cloneFormFields(sourceFields)
	clones := []models.Event{clone}
	copiedFiles, err := h.assignBannerCopies(source.BannerFile, clones)
	if err != nil {
		return err
	}
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		h.cleanupBannerCopies(copiedFiles)
		return err
	}
	ids, err := h.repo().CreateClones(c.Context(), uid, clones, exactSlug)
	if err != nil {
		h.cleanupBannerCopies(copiedFiles)
		return err
	}
	created, err := h.authorizeEventID(c, ids[0], permission.EventsView)
	if err != nil {
		return err
	}
	decorateEvent(&created)
	return dtos.Created(c, created, "Acara berhasil diduplikasi sebagai draf.")
}

func (h *EventHandler) CreateRecurrences(c fiber.Ctx) error {
	source, err := h.authorizeEvent(c, permission.EventsCreate)
	if err != nil {
		return err
	}
	var req recurrenceRequest
	if err = readJSON(c, &req); err != nil {
		return err
	}
	clones, err := buildRecurringEvents(source, req)
	if err != nil {
		return err
	}
	sourceSessions, err := h.repo().ListSessions(c.Context(), source.ID)
	if err != nil {
		return err
	}
	sourceFields, err := h.repo().ListFormFields(c.Context(), source.ID)
	if err != nil {
		return err
	}
	for i := range clones {
		clones[i].IsSeries = true
		clones[i].Sessions, err = shiftEventSessions(sourceSessions, clones[i].StartsAt.Sub(source.StartsAt))
		if err != nil {
			return err
		}
		clones[i].FormFields = cloneFormFields(sourceFields)
	}
	copiedFiles, err := h.assignBannerCopies(source.BannerFile, clones)
	if err != nil {
		return err
	}
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		h.cleanupBannerCopies(copiedFiles)
		return err
	}
	ids, err := h.repo().CreateClones(c.Context(), uid, clones, false)
	if err != nil {
		h.cleanupBannerCopies(copiedFiles)
		return err
	}
	created := make([]models.Event, 0, len(ids))
	for _, id := range ids {
		ev, err := h.authorizeEventID(c, id, permission.EventsView)
		if err != nil {
			return err
		}
		decorateEvent(&ev)
		created = append(created, ev)
	}
	return dtos.Created(c, created, fmt.Sprintf("%d jadwal berulang berhasil dibuat sebagai draf.", len(created)))
}
