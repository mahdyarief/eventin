package repositories

import (
	"strings"
	"testing"

	"eventin/internal/models"
)

func TestSlugWithCounter(t *testing.T) {
	if got := slugWithCounter("kajian-jumat", 1); got != "kajian-jumat" {
		t.Fatalf("counter 1 = %q", got)
	}
	if got := slugWithCounter("kajian-jumat", 2); got != "kajian-jumat-2" {
		t.Fatalf("counter 2 = %q", got)
	}
	longBase := strings.Repeat("a", 100)
	got := slugWithCounter(longBase, 12)
	if len(got) > maxSlugLength || !strings.HasSuffix(got, "-12") {
		t.Fatalf("long counter slug = %q (len=%d)", got, len(got))
	}
}

func TestPickAvailableSlug(t *testing.T) {
	existing := map[string]bool{
		"kajian-salinan":   true,
		"kajian-salinan-2": true,
	}
	got, err := pickAvailableSlug(existing, "kajian-salinan")
	if err != nil {
		t.Fatalf("pickAvailableSlug() error: %v", err)
	}
	if got != "kajian-salinan-3" {
		t.Fatalf("got %q, want %q", got, "kajian-salinan-3")
	}
}

func TestInsertDraftCloneCopiesAccessAndWaitlistSettings(t *testing.T) {
	for _, col := range []string{"waitlist_offer_hours", "is_private", "is_series", "require_approval", "allow_reentry"} {
		if !strings.Contains(insertDraftCloneQuery, col) {
			t.Fatalf("insertDraftCloneQuery missing column %q", col)
		}
	}
	if !strings.Contains(insertDraftCloneQuery, "$41") {
		t.Fatalf("insertDraftCloneQuery missing $41 placeholder:\n%s", insertDraftCloneQuery)
	}

	ev := models.Event{
		WaitlistOfferHours: 48,
		IsPrivate:          true,
		IsSeries:           true,
		RequireApproval:    true,
		AllowReentry:       true,
	}
	args := draftCloneArgs(ev, "kajian-salinan")
	if len(args) != 41 {
		t.Fatalf("len(draftCloneArgs) = %d, want 41", len(args))
	}
	if args[19] != 48 || args[20] != true || args[21] != true || args[22] != true || args[23] != true {
		t.Fatalf("unexpected access/waitlist args: offer_hours=%v private=%v series=%v approval=%v reentry=%v",
			args[19], args[20], args[21], args[22], args[23])
	}

	defaulted := draftCloneArgs(models.Event{WaitlistOfferHours: 0}, "kajian-default")
	if defaulted[19] != models.DefaultWaitlistOfferHours {
		t.Fatalf("zero WaitlistOfferHours = %v, want default %d", defaulted[19], models.DefaultWaitlistOfferHours)
	}
}
