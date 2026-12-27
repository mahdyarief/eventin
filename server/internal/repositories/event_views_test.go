package repositories

import (
	"testing"
	"time"
)

func TestNormalizeViewDateUsesUTC(t *testing.T) {
	jakarta := time.FixedZone("WIB", 7*3600)
	at := time.Date(2026, 12, 27, 2, 30, 0, 0, jakarta) // 2026-12-26 19:30 UTC
	if got := normalizeViewDate(at); got != "2026-12-26" {
		t.Fatalf("normalizeViewDate() = %q, want %q", got, "2026-12-26")
	}
}
