package eventcomms

import (
	"fmt"
	"html"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/google/uuid"

	"eventin/internal/lib/emailqueue"
	"eventin/internal/lib/emailtpl"
)

// SoonLeadTime is how long before the event start the "menjelang acara" reminder fires.
const SoonLeadTime = 2 * time.Hour

// ReminderKinds lists all automatic reminder job kinds in display order.
var ReminderKinds = []string{
	emailqueue.KindReminderH1,
	emailqueue.KindReminderSoon,
}

// EventSummary holds the event details needed to schedule and render comms emails.
type EventSummary struct {
	ID       uuid.UUID
	Slug     string
	Title    string
	Location string
	Gate     string
	StartsAt time.Time
	Timezone string
}

// AttendeeSummary holds the attendee fields needed to personalize reminder and announcement emails.
type AttendeeSummary struct {
	RegistrationID uuid.UUID
	Name           string
	Email          string
	SessionTitle   string
	Area           string
	Gate           string
}

// ReminderSchedule holds UTC send times for upcoming reminders (nil when already in the past).
type ReminderSchedule struct {
	H1   *time.Time
	Soon *time.Time
}

// Action describes what reschedule should do with an existing pending reminder job.
type Action string

const (
	ActionKeep   Action = "keep"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
)

// ReminderLabel returns a human-readable Indonesian label for a reminder kind.
func ReminderLabel(kind string) string {
	switch kind {
	case emailqueue.KindReminderH1:
		return "Pengingat H-1"
	case emailqueue.KindReminderSoon:
		return "Menjelang acara (2 jam sebelumnya)"
	default:
		return kind
	}
}

func loadLocation(timezone string) (*time.Location, error) {
	tz := strings.TrimSpace(timezone)
	if tz == "" || tz == "Local" {
		return nil, fmt.Errorf("zona waktu acara tidak valid: %q", timezone)
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("zona waktu acara tidak valid: %q: %w", timezone, err)
	}
	return loc, nil
}

// ReminderTimeForKind computes the exact UTC send time for kind relative to startsAt in timezone.
// H-1 subtracts one calendar day in the event timezone so DST transitions stay aligned.
func ReminderTimeForKind(startsAt time.Time, timezone, kind string) (time.Time, error) {
	if startsAt.IsZero() {
		return time.Time{}, fmt.Errorf("waktu mulai acara kosong")
	}
	loc, err := loadLocation(timezone)
	if err != nil {
		return time.Time{}, err
	}
	localStart := startsAt.In(loc)
	switch kind {
	case emailqueue.KindReminderH1:
		return localStart.AddDate(0, 0, -1).UTC(), nil
	case emailqueue.KindReminderSoon:
		return localStart.Add(-SoonLeadTime).UTC(), nil
	default:
		return time.Time{}, fmt.Errorf("jenis pengingat tidak dikenal: %q", kind)
	}
}

// ComputeReminderTimes returns the future reminder send times for startsAt in timezone.
// Reminders whose computed time is at or before now are omitted (nil).
func ComputeReminderTimes(startsAt time.Time, timezone string, now time.Time) (ReminderSchedule, error) {
	h1, err := ReminderTimeForKind(startsAt, timezone, emailqueue.KindReminderH1)
	if err != nil {
		return ReminderSchedule{}, err
	}
	soon, err := ReminderTimeForKind(startsAt, timezone, emailqueue.KindReminderSoon)
	if err != nil {
		return ReminderSchedule{}, err
	}
	var out ReminderSchedule
	if h1.After(now) {
		out.H1 = &h1
	}
	if soon.After(now) {
		out.Soon = &soon
	}
	return out, nil
}

// PlanPendingAction decides whether an existing pending reminder row should be kept,
// updated to newScheduledAt, or deleted when its target time has already passed.
func PlanPendingAction(currentScheduledAt, newScheduledAt, now time.Time, forceContent bool) Action {
	if !newScheduledAt.After(now) {
		return ActionDelete
	}
	if forceContent || !currentScheduledAt.UTC().Equal(newScheduledAt.UTC()) {
		return ActionUpdate
	}
	return ActionKeep
}

// ReminderIdempotencyKey builds the deterministic key ensuring at most one job
// exists per (kind, registration_id).
func ReminderIdempotencyKey(kind string, registrationID uuid.UUID) string {
	return fmt.Sprintf("%s:%s", kind, registrationID.String())
}

// AnnouncementIdempotencyKey builds the deterministic key ensuring at most one
// announcement job is enqueued per (batchID, registration_id).
func AnnouncementIdempotencyKey(batchID string, registrationID uuid.UUID) string {
	return fmt.Sprintf("announcement:%s:%s", strings.TrimSpace(batchID), registrationID.String())
}

// FormatEventTime formats startsAt in the event's IANA timezone.
func FormatEventTime(startsAt time.Time, timezone string) string {
	if startsAt.IsZero() {
		return ""
	}
	loc, err := loadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	return startsAt.In(loc).Format("02 Jan 2006 15:04 MST")
}

func effectiveGate(attendeeGate, eventGate string) string {
	if strings.TrimSpace(attendeeGate) != "" {
		return strings.TrimSpace(attendeeGate)
	}
	return strings.TrimSpace(eventGate)
}

func formatArea(area string) string {
	switch strings.ToLower(strings.TrimSpace(area)) {
	case "ikhwan":
		return "Ikhwan"
	case "akhwat":
		return "Akhwat"
	default:
		return strings.TrimSpace(area)
	}
}

func buildDetailsList(event EventSummary, attendee AttendeeSummary) (text string, htmlList string) {
	when := FormatEventTime(event.StartsAt, event.Timezone)
	gate := effectiveGate(attendee.Gate, event.Gate)
	area := formatArea(attendee.Area)

	var tb strings.Builder
	var hb strings.Builder
	hb.WriteString("<ul>")

	addRow := func(label, value string) {
		v := strings.TrimSpace(value)
		if v == "" {
			return
		}
		fmt.Fprintf(&tb, "- %s: %s\n", label, v)
		fmt.Fprintf(&hb, "<li><strong>%s:</strong> %s</li>", html.EscapeString(label), html.EscapeString(v))
	}

	addRow("Waktu", when)
	addRow("Lokasi", event.Location)
	addRow("Sesi", attendee.SessionTitle)
	addRow("Area", area)
	addRow("Gerbang", gate)

	hb.WriteString("</ul>")
	return tb.String(), hb.String()
}

// BuildReminderEmail renders the branded HTML and plain-text email for a reminder job.
func BuildReminderEmail(kind string, event EventSummary, attendee AttendeeSummary, org emailtpl.TemplateData) emailtpl.RenderedEmail {
	prefix := "Pengingat H-1"
	intro := "Besok acara yang Anda ikuti akan dilaksanakan."
	if kind == emailqueue.KindReminderSoon {
		prefix = "Pengingat Acara"
		intro = "Acara yang Anda ikuti akan segera dimulai (sekitar 2 jam lagi)."
	}
	subject := fmt.Sprintf("%s — %s", prefix, event.Title)
	detailsText, detailsHTML := buildDetailsList(event, attendee)

	text := fmt.Sprintf(
		"Assalamu’alaikum %s,\n\n%s\n\n%s\nMohon hadir tepat waktu dan siapkan tiket QR Anda saat check-in.\n\nJazakallahu khairan.",
		attendee.Name, intro, detailsText,
	)
	bodyHTML := fmt.Sprintf(
		"<p>Assalamu’alaikum <strong>%s</strong>,</p><p>%s</p>%s<p>Mohon hadir tepat waktu dan siapkan tiket QR Anda saat check-in.</p><p>Jazakallahu khairan.</p>",
		html.EscapeString(attendee.Name),
		html.EscapeString(intro),
		detailsHTML,
	)
	org.Event = event.Title
	return emailtpl.RenderedEmail{
		Subject: subject,
		Text:    text,
		HTML:    emailtpl.WrapBrandedHTML(subject, bodyHTML, org),
	}
}

// BuildAnnouncementEmail renders a branded change announcement email for an active attendee.
func BuildAnnouncementEmail(subject, message string, event EventSummary, attendee AttendeeSummary, org emailtpl.TemplateData) emailtpl.RenderedEmail {
	cleanSubject := strings.TrimSpace(subject)
	cleanMessage := strings.TrimSpace(message)
	detailsText, detailsHTML := buildDetailsList(event, attendee)

	text := fmt.Sprintf(
		"Assalamu’alaikum %s,\n\n%s\n\nInformasi acara terkini (%s):\n%s\nJazakallahu khairan.",
		attendee.Name, cleanMessage, event.Title, detailsText,
	)
	escapedMsg := strings.ReplaceAll(html.EscapeString(cleanMessage), "\n", "<br />")
	bodyHTML := fmt.Sprintf(
		"<p>Assalamu’alaikum <strong>%s</strong>,</p><p>%s</p><p><strong>Informasi acara terkini (%s):</strong></p>%s<p>Jazakallahu khairan.</p>",
		html.EscapeString(attendee.Name),
		escapedMsg,
		html.EscapeString(event.Title),
		detailsHTML,
	)
	org.Event = event.Title
	return emailtpl.RenderedEmail{
		Subject: cleanSubject,
		Text:    text,
		HTML:    emailtpl.WrapBrandedHTML(cleanSubject, bodyHTML, org),
	}
}
