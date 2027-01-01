package handlers

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/emailqueue"
	"eventin/internal/lib/eventcomms"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

const (
	maxAnnouncementSubjectRunes = 160
	maxAnnouncementMessageRunes = 5000
	maxAnnouncementKeyLen       = 120
)

func eventSummaryFromModel(e models.Event) eventcomms.EventSummary {
	return eventcomms.EventSummary{
		ID:           e.ID,
		Slug:         e.Slug,
		Title:        e.Title,
		Location:     e.Location,
		Gate:         e.Gate,
		StartsAt:     e.StartsAt,
		Timezone:     e.Timezone,
		HijriDate:    e.HijriDate,
		EndTimeLabel: e.EndTimeLabel,
		Price:        e.Price,
	}
}

func isSchedulableEventStatus(status string) bool {
	return status == models.EventStatusPublished || status == models.EventStatusClosed
}

func shouldSyncTicketReminders(e models.Event) bool {
	return e.ID != uuid.Nil && isSchedulableEventStatus(e.Status) && !e.StartsAt.IsZero() && strings.TrimSpace(e.Timezone) != ""
}

func (h *EventHandler) maybeSyncTicketReminders(ctx context.Context, e models.Event) {
	if !shouldSyncTicketReminders(e) {
		return
	}
	if _, err := h.syncEventReminders(ctx, e, false); err != nil {
		h.app.Logger.Error("failed to sync reminders for attendee", "event_id", e.ID, "error", err)
	}
}

func (h *EventHandler) syncEventReminders(ctx context.Context, e models.Event, forceContent bool) (repositories.ReminderSyncCounts, error) {
	if !isSchedulableEventStatus(e.Status) {
		deleted, err := h.app.Repositories.EmailJob.DeletePendingReminders(ctx, e.ID)
		return repositories.ReminderSyncCounts{Deleted: deleted}, err
	}

	now := time.Now().UTC()
	sched, err := eventcomms.ComputeReminderTimes(e.StartsAt, e.Timezone, now)
	if err != nil {
		return repositories.ReminderSyncCounts{}, err
	}

	attendees, err := h.app.Repositories.EmailJob.ListActiveAttendeesForComms(ctx, e.ID)
	if err != nil {
		return repositories.ReminderSyncCounts{}, err
	}

	org := h.organizerData(ctx)
	summary := eventSummaryFromModel(e)
	drafts := make([]repositories.ReminderJobDraft, 0, len(attendees)*2)

	appendDraft := func(kind string, sendAt *time.Time, a eventcomms.AttendeeSummary) error {
		if sendAt == nil {
			return nil
		}
		rendered := eventcomms.BuildReminderEmail(kind, summary, a, org)
		payload, err := json.Marshal(emailqueue.JobPayload{
			Text: rendered.Text,
			HTML: rendered.HTML,
		})
		if err != nil {
			return err
		}
		drafts = append(drafts, repositories.ReminderJobDraft{
			EventID:        e.ID,
			RegistrationID: a.RegistrationID,
			Kind:           kind,
			Recipient:      a.Email,
			Subject:        rendered.Subject,
			Payload:        payload,
			ScheduledAt:    *sendAt,
			IdempotencyKey: eventcomms.ReminderIdempotencyKey(kind, a.RegistrationID),
		})
		return nil
	}

	for _, a := range attendees {
		if err := appendDraft(emailqueue.KindReminderH1, sched.H1, a); err != nil {
			return repositories.ReminderSyncCounts{}, err
		}
		if err := appendDraft(emailqueue.KindReminderSoon, sched.Soon, a); err != nil {
			return repositories.ReminderSyncCounts{}, err
		}
	}

	return h.app.Repositories.EmailJob.SyncEventReminders(ctx, e.ID, drafts, now, forceContent)
}

func (h *EventHandler) cancelPendingReminders(ctx context.Context, eventID uuid.UUID) {
	if _, err := h.app.Repositories.EmailJob.DeletePendingReminders(ctx, eventID); err != nil {
		h.app.Logger.Error("failed to cancel pending reminders", "event_id", eventID, "error", err)
	}
}

func (h *EventHandler) GetReminders(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.CommsSend)
	if err != nil {
		return err
	}
	status, err := h.app.Repositories.EmailJob.ReminderStatus(c.Context(), e.ID, e.StartsAt, e.Timezone, time.Now().UTC())
	if err != nil {
		return err
	}
	return dtos.OK(c, status)
}

func (h *EventHandler) SyncReminders(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.CommsSend)
	if err != nil {
		return err
	}
	counts, err := h.syncEventReminders(c.Context(), e, true)
	if err != nil {
		return err
	}
	status, err := h.app.Repositories.EmailJob.ReminderStatus(c.Context(), e.ID, e.StartsAt, e.Timezone, time.Now().UTC())
	if err != nil {
		return err
	}
	return dtos.OK(c, models.ReminderSyncResult{
		Inserted: counts.Inserted,
		Updated:  counts.Updated,
		Deleted:  counts.Deleted,
		Status:   status,
	})
}

func validateAnnouncementRequest(req *models.EventAnnouncementRequest) error {
	req.Subject = strings.TrimSpace(req.Subject)
	req.Message = strings.TrimSpace(req.Message)
	req.IdempotencyKey = strings.TrimSpace(req.IdempotencyKey)

	subjLen := utf8.RuneCountInString(req.Subject)
	if subjLen == 0 || subjLen > maxAnnouncementSubjectRunes {
		return apperr.New(apperr.KindBadRequest, "Subjek pengumuman wajib diisi (maksimal 160 karakter).")
	}
	msgLen := utf8.RuneCountInString(req.Message)
	if msgLen == 0 || msgLen > maxAnnouncementMessageRunes {
		return apperr.New(apperr.KindBadRequest, "Isi pengumuman wajib diisi (maksimal 5.000 karakter).")
	}
	if len(req.IdempotencyKey) > maxAnnouncementKeyLen {
		return apperr.New(apperr.KindBadRequest, "Kunci idempotensi terlalu panjang.")
	}
	if req.IdempotencyKey == "" {
		req.IdempotencyKey = uuid.NewString()
	}
	return nil
}

func (h *EventHandler) SendAnnouncement(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.CommsSend)
	if err != nil {
		return err
	}
	var req models.EventAnnouncementRequest
	if err := readJSON(c, &req); err != nil {
		return err
	}
	if err := validateAnnouncementRequest(&req); err != nil {
		return err
	}
	attendees, err := h.app.Repositories.EmailJob.ListActiveAttendeesForComms(c.Context(), e.ID)
	if err != nil {
		return err
	}
	if len(attendees) == 0 {
		return apperr.New(apperr.KindBadRequest, "Belum ada peserta aktif untuk menerima pengumuman.")
	}

	org := h.organizerData(c.Context())
	summary := eventSummaryFromModel(e)
	drafts := make([]repositories.AnnouncementJobDraft, 0, len(attendees))
	for _, a := range attendees {
		rendered := eventcomms.BuildAnnouncementEmail(req.Subject, req.Message, summary, a, org)
		payload, err := json.Marshal(emailqueue.JobPayload{
			Text: rendered.Text,
			HTML: rendered.HTML,
		})
		if err != nil {
			return err
		}
		drafts = append(drafts, repositories.AnnouncementJobDraft{
			EventID:        e.ID,
			RegistrationID: a.RegistrationID,
			Recipient:      a.Email,
			Subject:        rendered.Subject,
			Payload:        payload,
			IdempotencyKey: eventcomms.AnnouncementIdempotencyKey(req.IdempotencyKey, a.RegistrationID),
		})
	}

	queued, skipped, err := h.app.Repositories.EmailJob.EnqueueAnnouncementJobs(c.Context(), drafts)
	if err != nil {
		return err
	}
	return dtos.OK(c, models.EventAnnouncementResult{
		BatchID:    req.IdempotencyKey,
		Recipients: len(attendees),
		Queued:     queued,
		Skipped:    skipped,
	})
}
