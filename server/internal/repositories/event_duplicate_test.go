package repositories

import (
	"strings"
	"testing"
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
