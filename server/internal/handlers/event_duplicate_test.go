package handlers

import (
	"strings"
	"testing"
	"time"

	"eventin/internal/models"
)

func TestBuildDuplicateEventDefaultsAndDraftStatus(t *testing.T) {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	cancelledAt := now.Add(-time.Hour)
	archivedAt := now.Add(-30 * time.Minute)
	source := validEventForTest()
	source.Status = models.EventStatusCancelled
	source.CancelledAt = &cancelledAt
	source.CancelReason = "Cuaca"
	source.ArchivedAt = &archivedAt
	source.Registered = 42
	source.CheckedIn = 30
	source.DescriptionHTML = `<p onclick="evil()">Detail</p><script>alert(1)</script>`
	source.IsPrivate = true
	source.RequireApproval = true
	source.AllowReentry = true
	source.WaitlistOfferHours = 48
	source.Price = 50_000

	clone, exactSlug, err := buildDuplicateEvent(source, duplicateEventRequest{})
	if err != nil {
		t.Fatalf("buildDuplicateEvent() unexpected error: %v", err)
	}
	if exactSlug {
		t.Fatalf("expected auto-generated slug (exactSlug=false)")
	}
	if clone.Status != models.EventStatusDraft {
		t.Fatalf("Status = %q, want %q", clone.Status, models.EventStatusDraft)
	}
	if !clone.IsPrivate || !clone.RequireApproval || !clone.AllowReentry || clone.WaitlistOfferHours != 48 {
		t.Fatalf("expected access/waitlist settings preserved: private=%v approval=%v reentry=%v offer_hours=%d",
			clone.IsPrivate, clone.RequireApproval, clone.AllowReentry, clone.WaitlistOfferHours)
	}
	if clone.Price != 50_000 {
		t.Fatalf("Price = %d, want 50000", clone.Price)
	}
	if clone.Title != "Kajian Jumat (Salinan)" {
		t.Fatalf("Title = %q, want %q", clone.Title, "Kajian Jumat (Salinan)")
	}
	if clone.Slug != "kajian-jumat-salinan" {
		t.Fatalf("Slug = %q, want %q", clone.Slug, "kajian-jumat-salinan")
	}
	if clone.CancelledAt != nil || clone.CancelReason != "" || clone.ArchivedAt != nil {
		t.Fatalf("lifecycle metadata should be cleared on duplicate: %+v", clone)
	}
	if clone.Registered != 0 || clone.CheckedIn != 0 {
		t.Fatalf("attendance counts should not be copied: reg=%d check=%d", clone.Registered, clone.CheckedIn)
	}
	if clone.DescriptionHTML != "<p>Detail</p>" {
		t.Fatalf("DescriptionHTML = %q, want %q", clone.DescriptionHTML, "<p>Detail</p>")
	}
	if !clone.StartsAt.Equal(source.StartsAt) || !clone.RegistrationOpensAt.Equal(source.RegistrationOpensAt) || !clone.RegistrationClosesAt.Equal(source.RegistrationClosesAt) {
		t.Fatalf("expected source dates preserved when omitted")
	}
}

func TestBuildDuplicateEventShiftsDatesAndValidates(t *testing.T) {
	source := validEventForTest()
	newStart := source.StartsAt.Add(7 * 24 * time.Hour)
	clone, exactSlug, err := buildDuplicateEvent(source, duplicateEventRequest{
		Title:    "  Kajian Pekan Depan ",
		Slug:     "kajian-pekan-depan",
		StartsAt: &newStart,
	})
	if err != nil {
		t.Fatalf("buildDuplicateEvent() unexpected error: %v", err)
	}
	if !exactSlug || clone.Slug != "kajian-pekan-depan" || clone.Title != "Kajian Pekan Depan" {
		t.Fatalf("unexpected title/slug: exact=%v slug=%q title=%q", exactSlug, clone.Slug, clone.Title)
	}
	if !clone.RegistrationOpensAt.Equal(source.RegistrationOpensAt.Add(7 * 24 * time.Hour)) {
		t.Fatalf("registration opens not shifted: %v", clone.RegistrationOpensAt)
	}
	if !clone.RegistrationClosesAt.Equal(source.RegistrationClosesAt.Add(7 * 24 * time.Hour)) {
		t.Fatalf("registration closes not shifted: %v", clone.RegistrationClosesAt)
	}

	if _, _, err := buildDuplicateEvent(source, duplicateEventRequest{Slug: "Invalid Slug!"}); err == nil {
		t.Fatalf("expected error for invalid slug")
	}
	if _, _, err := buildDuplicateEvent(source, duplicateEventRequest{Title: strings.Repeat("a", maxEventTitleLength+1)}); err == nil {
		t.Fatalf("expected error for overlong title")
	}
	badClose := source.RegistrationOpensAt.Add(-time.Hour)
	if _, _, err := buildDuplicateEvent(source, duplicateEventRequest{RegistrationClosesAt: &badClose}); err == nil {
		t.Fatalf("expected error when registration closes before opens")
	}
}

func TestBuildRecurringEventsWeeklyAndMonthly(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	source := validEventForTest()
	source.StartsAt = time.Date(2027, 1, 1, 19, 30, 0, 0, loc).UTC()
	source.RegistrationOpensAt = source.StartsAt.Add(-7 * 24 * time.Hour)
	source.RegistrationClosesAt = source.StartsAt.Add(-1 * time.Hour)
	source.IsPrivate = true
	source.RequireApproval = true
	source.AllowReentry = true
	source.WaitlistOfferHours = 36

	weekly, err := buildRecurringEvents(source, recurrenceRequest{
		Frequency: "weekly",
		Interval:  1,
		Count:     3,
	})
	if err != nil {
		t.Fatalf("weekly buildRecurringEvents() unexpected error: %v", err)
	}
	if len(weekly) != 3 {
		t.Fatalf("got %d weekly events, want 3", len(weekly))
	}
	wantDates := []string{"2027-01-08", "2027-01-15", "2027-01-22"}
	for i, wantDate := range wantDates {
		ev := weekly[i]
		if ev.Status != models.EventStatusDraft {
			t.Fatalf("weekly[%d].Status = %q, want draft", i, ev.Status)
		}
		if !ev.IsPrivate || !ev.RequireApproval || !ev.AllowReentry || ev.WaitlistOfferHours != 36 {
			t.Fatalf("weekly[%d] access/waitlist settings not copied: private=%v approval=%v reentry=%v offer_hours=%d",
				i, ev.IsPrivate, ev.RequireApproval, ev.AllowReentry, ev.WaitlistOfferHours)
		}
		if gotDate := ev.StartsAt.In(loc).Format("2006-01-02"); gotDate != wantDate {
			t.Fatalf("weekly[%d] date = %s, want %s", i, gotDate, wantDate)
		}
		if gotSlug := ev.Slug; gotSlug != "kajian-jumat-"+wantDate {
			t.Fatalf("weekly[%d].Slug = %q, want %q", i, gotSlug, "kajian-jumat-"+wantDate)
		}
		if ev.StartsAt.Sub(ev.RegistrationOpensAt) != 7*24*time.Hour {
			t.Fatalf("weekly[%d] registration opens delta mismatch", i)
		}
		if ev.StartsAt.Sub(ev.RegistrationClosesAt) != time.Hour {
			t.Fatalf("weekly[%d] registration closes delta mismatch", i)
		}
	}

	// Monthly clamping across Jan 31 -> Feb 28 (non-leap) -> Mar 31 -> Apr 30.
	source.StartsAt = time.Date(2027, 1, 31, 9, 0, 0, 0, loc).UTC()
	source.RegistrationOpensAt = source.StartsAt.Add(-48 * time.Hour)
	source.RegistrationClosesAt = source.StartsAt.Add(-1 * time.Hour)
	monthly, err := buildRecurringEvents(source, recurrenceRequest{
		Frequency: "monthly",
		Count:     3,
	})
	if err != nil {
		t.Fatalf("monthly buildRecurringEvents() unexpected error: %v", err)
	}
	wantMonthly := []string{"2027-02-28", "2027-03-31", "2027-04-30"}
	for i, wantDate := range wantMonthly {
		if gotDate := monthly[i].StartsAt.In(loc).Format("2006-01-02"); gotDate != wantDate {
			t.Fatalf("monthly[%d] date = %s, want %s", i, gotDate, wantDate)
		}
	}

	// Leap year Feb 29.
	source.StartsAt = time.Date(2028, 1, 31, 9, 0, 0, 0, loc).UTC()
	leap, err := buildRecurringEvents(source, recurrenceRequest{Frequency: "monthly", Count: 1})
	if err != nil {
		t.Fatalf("leap monthly error: %v", err)
	}
	if got := leap[0].StartsAt.In(loc).Format("2006-01-02"); got != "2028-02-29" {
		t.Fatalf("leap month date = %s, want 2028-02-29", got)
	}
}

func TestBuildRecurringEventsUntilAndValidation(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	source := validEventForTest()
	source.StartsAt = time.Date(2027, 1, 1, 19, 30, 0, 0, loc).UTC()
	source.RegistrationOpensAt = source.StartsAt.Add(-7 * 24 * time.Hour)
	source.RegistrationClosesAt = source.StartsAt.Add(-1 * time.Hour)

	untilEvents, err := buildRecurringEvents(source, recurrenceRequest{
		Frequency: "weekly",
		Until:     "2027-01-22",
	})
	if err != nil {
		t.Fatalf("until buildRecurringEvents() unexpected error: %v", err)
	}
	if len(untilEvents) != 3 {
		t.Fatalf("got %d events until 2027-01-22, want 3", len(untilEvents))
	}

	for _, tc := range []struct {
		name string
		req  recurrenceRequest
	}{
		{"invalid frequency", recurrenceRequest{Frequency: "daily", Count: 2}},
		{"interval too large", recurrenceRequest{Frequency: "weekly", Interval: 13, Count: 2}},
		{"missing count and until", recurrenceRequest{Frequency: "weekly"}},
		{"both count and until", recurrenceRequest{Frequency: "weekly", Count: 2, Until: "2027-02-01"}},
		{"count exceeds max", recurrenceRequest{Frequency: "weekly", Count: maxRecurrenceCount + 1}},
		{"bad until format", recurrenceRequest{Frequency: "weekly", Until: "22-01-2027"}},
		{"until before source start", recurrenceRequest{Frequency: "weekly", Until: "2026-12-31"}},
		{"until yields zero occurrences", recurrenceRequest{Frequency: "weekly", Until: "2027-01-03"}},
		{"until exceeds max occurrences", recurrenceRequest{Frequency: "weekly", Until: "2028-01-01"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := buildRecurringEvents(source, tc.req); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestFormatSlugWithSuffixLengthBound(t *testing.T) {
	longBase := strings.Repeat("a", 100)
	got := formatSlugWithSuffix(longBase, "-2027-01-08")
	if len(got) > maxEventSlugLength {
		t.Fatalf("slug length %d exceeds %d: %q", len(got), maxEventSlugLength, got)
	}
	if !strings.HasSuffix(got, "-2027-01-08") {
		t.Fatalf("slug %q missing expected suffix", got)
	}
}
