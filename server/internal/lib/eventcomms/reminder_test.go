package eventcomms

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/emailqueue"
	"eventin/internal/lib/emailtpl"
)

func TestComputeReminderTimesTimezones(t *testing.T) {
	// 2026-12-30 09:00 WIB == 2026-12-30 02:00 UTC
	wib, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	startsAt := time.Date(2026, 12, 30, 9, 0, 0, 0, wib).UTC()
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

	sched, err := ComputeReminderTimes(startsAt, "Asia/Jakarta", now)
	if err != nil {
		t.Fatalf("ComputeReminderTimes failed: %v", err)
	}
	if sched.H1 == nil || sched.Soon == nil {
		t.Fatalf("expected both H1 and Soon scheduled, got H1=%v Soon=%v", sched.H1, sched.Soon)
	}
	wantH1 := time.Date(2026, 12, 29, 9, 0, 0, 0, wib).UTC()
	wantSoon := time.Date(2026, 12, 30, 7, 0, 0, 0, wib).UTC()
	if !sched.H1.Equal(wantH1) {
		t.Errorf("H1 = %s, want %s", sched.H1, wantH1)
	}
	if !sched.Soon.Equal(wantSoon) {
		t.Errorf("Soon = %s, want %s", sched.Soon, wantSoon)
	}

	// WITA (+8): 09:00 WITA == 01:00 UTC
	wita, _ := time.LoadLocation("Asia/Makassar")
	startsWITA := time.Date(2026, 12, 30, 9, 0, 0, 0, wita).UTC()
	schedWITA, err := ComputeReminderTimes(startsWITA, "Asia/Makassar", now)
	if err != nil {
		t.Fatal(err)
	}
	if !schedWITA.H1.Equal(time.Date(2026, 12, 29, 1, 0, 0, 0, time.UTC)) {
		t.Errorf("WITA H1 = %s, want 2026-12-29T01:00:00Z", schedWITA.H1)
	}
	if !schedWITA.Soon.Equal(time.Date(2026, 12, 29, 23, 0, 0, 0, time.UTC)) {
		t.Errorf("WITA Soon = %s, want 2026-12-29T23:00:00Z", schedWITA.Soon)
	}
}

func TestComputeReminderTimesRespectsDST(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	// DST spring-forward happens on 2026-03-08 02:00 in America/New_York.
	startsAt := time.Date(2026, 3, 8, 10, 0, 0, 0, ny).UTC()
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	sched, err := ComputeReminderTimes(startsAt, "America/New_York", now)
	if err != nil {
		t.Fatal(err)
	}
	// Calendar H-1 is 2026-03-07 10:00 EST (UTC-5) == 15:00 UTC (23 hours earlier in elapsed time).
	wantH1 := time.Date(2026, 3, 7, 10, 0, 0, 0, ny).UTC()
	if sched.H1 == nil || !sched.H1.Equal(wantH1) {
		t.Errorf("DST H1 = %v, want %s", sched.H1, wantH1)
	}
}

func TestComputeReminderTimesSkipsPast(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	// Event is 10 hours away: H-1 is in the past, Soon (T-2h) is in the future.
	startsSoon := now.Add(10 * time.Hour)
	sched, err := ComputeReminderTimes(startsSoon, "Asia/Jakarta", now)
	if err != nil {
		t.Fatal(err)
	}
	if sched.H1 != nil {
		t.Errorf("expected H1 nil when past, got %s", sched.H1)
	}
	if sched.Soon == nil || !sched.Soon.Equal(now.Add(8*time.Hour)) {
		t.Errorf("expected Soon at %s, got %v", now.Add(8*time.Hour), sched.Soon)
	}

	// Event is 1 hour away: both H-1 and Soon are past.
	schedPast, err := ComputeReminderTimes(now.Add(time.Hour), "Asia/Jakarta", now)
	if err != nil {
		t.Fatal(err)
	}
	if schedPast.H1 != nil || schedPast.Soon != nil {
		t.Errorf("expected both nil, got H1=%v Soon=%v", schedPast.H1, schedPast.Soon)
	}
}

func TestPlanPendingActionOnReschedule(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	oldTime := now.Add(24 * time.Hour)
	movedTime := now.Add(48 * time.Hour)
	pastTime := now.Add(-1 * time.Hour)

	if got := PlanPendingAction(oldTime, oldTime, now, false); got != ActionKeep {
		t.Errorf("unchanged time: got %s, want %s", got, ActionKeep)
	}
	if got := PlanPendingAction(oldTime, movedTime, now, false); got != ActionUpdate {
		t.Errorf("rescheduled time: got %s, want %s", got, ActionUpdate)
	}
	if got := PlanPendingAction(oldTime, oldTime, now, true); got != ActionUpdate {
		t.Errorf("forced content refresh: got %s, want %s", got, ActionUpdate)
	}
	if got := PlanPendingAction(oldTime, pastTime, now, false); got != ActionDelete {
		t.Errorf("moved into past: got %s, want %s", got, ActionDelete)
	}
}

func TestIdempotencyKeysUniqueAndDeterministic(t *testing.T) {
	regA := uuid.New()
	regB := uuid.New()

	k1 := ReminderIdempotencyKey(emailqueue.KindReminderH1, regA)
	k2 := ReminderIdempotencyKey(emailqueue.KindReminderH1, regA)
	k3 := ReminderIdempotencyKey(emailqueue.KindReminderSoon, regA)
	k4 := ReminderIdempotencyKey(emailqueue.KindReminderH1, regB)

	if k1 != k2 {
		t.Errorf("expected deterministic key, got %q vs %q", k1, k2)
	}
	if k1 == k3 || k1 == k4 {
		t.Errorf("expected distinct keys across kind and registration: %q %q %q", k1, k3, k4)
	}

	a1 := AnnouncementIdempotencyKey("batch-1", regA)
	a2 := AnnouncementIdempotencyKey("batch-2", regA)
	if a1 == a2 {
		t.Errorf("expected distinct announcement keys across batches: %q vs %q", a1, a2)
	}
}

func TestBuildReminderAndAnnouncementEmails(t *testing.T) {
	wib, _ := time.LoadLocation("Asia/Jakarta")
	event := EventSummary{
		ID:        uuid.New(),
		Slug:      "kajian-ahad",
		Title:     "Kajian Ahad <Pagi>",
		Location:  "Masjid Al-Ikhlas",
		Gate:      "Gerbang Utama",
		StartsAt:  time.Date(2026, 12, 30, 9, 0, 0, 0, wib).UTC(),
		Timezone:  "Asia/Jakarta",
		HijriDate: "20 Rajab 1448 H",
	}
	attendee := AttendeeSummary{
		RegistrationID: uuid.New(),
		Name:           "Ahmad <script>alert(1)</script>",
		Email:          "ahmad@example.com",
		SessionTitle:   "Sesi 1",
		Area:           "ikhwan",
	}
	org := emailtpl.TemplateData{OrganizerAppName: "Eventin", OrganizerName: "Masjid Al-Ikhlas"}

	rem := BuildReminderEmail(emailqueue.KindReminderH1, event, attendee, org)
	if !strings.Contains(rem.Subject, "Pengingat H-1") {
		t.Errorf("unexpected reminder subject: %q", rem.Subject)
	}
	if strings.Contains(rem.HTML, "<script>") {
		t.Errorf("reminder HTML must escape attendee name")
	}
	if !strings.Contains(rem.HTML, "Rabu, 30 Desember 2026 / 20 Rajab 1448 H · 09.00 WIB") {
		t.Errorf("reminder HTML should include formatted event time in WIB, got: %s", rem.HTML)
	}
	if !strings.Contains(rem.HTML, "<strong>HTM:</strong> Gratis") {
		t.Errorf("reminder HTML should show a zero price as free, got: %s", rem.HTML)
	}

	ann := BuildAnnouncementEmail("Perubahan Jadwal", "Jadwal diundur 1 jam.\nMohon diperhatikan.", event, attendee, org)
	if ann.Subject != "Perubahan Jadwal" {
		t.Errorf("unexpected announcement subject: %q", ann.Subject)
	}
	if !strings.Contains(ann.HTML, "Jadwal diundur 1 jam.<br />Mohon diperhatikan.") {
		t.Errorf("announcement HTML should preserve line breaks safely")
	}
	if strings.Contains(ann.HTML, "<script>") {
		t.Errorf("announcement HTML must escape attendee name")
	}
}
