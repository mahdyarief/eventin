package handlers

import (
	"testing"
	"time"

	"eventin/internal/models"
)

func TestCalculateConversionRate(t *testing.T) {
	tests := []struct {
		name       string
		registered int
		pageViews  int64
		want       float64
	}{
		{name: "zero views", registered: 5, pageViews: 0, want: 0},
		{name: "zero registered", registered: 0, pageViews: 100, want: 0},
		{name: "negative views", registered: 5, pageViews: -1, want: 0},
		{name: "exact half", registered: 5, pageViews: 10, want: 50},
		{name: "rounded one decimal", registered: 1, pageViews: 3, want: 33.3},
		{name: "rounded up", registered: 2, pageViews: 3, want: 66.7},
		{name: "exceeds 100 when registered before tracking", registered: 12, pageViews: 10, want: 120},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := calculateConversionRate(tc.registered, tc.pageViews); got != tc.want {
				t.Fatalf("calculateConversionRate(%d, %d) = %v, want %v", tc.registered, tc.pageViews, got, tc.want)
			}
		})
	}
}

func TestPageViewDedupe(t *testing.T) {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	d := newPageViewDedupe(30*time.Minute, 2, func() time.Time { return now })

	keyA := pageViewKey("203.0.113.10", "kajian-ahad", now)
	keyB := pageViewKey("203.0.113.11", "kajian-ahad", now)
	keyC := pageViewKey("203.0.113.10", "kajian-sabtu", now)

	if !d.allow(keyA) {
		t.Fatal("first request for keyA should be allowed")
	}
	if d.allow(keyA) {
		t.Fatal("duplicate request for keyA within TTL should be suppressed")
	}
	if !d.allow(keyB) {
		t.Fatal("different IP keyB should be allowed")
	}

	// Exceeding maxSize evicts or clears so new keys are still accepted.
	if !d.allow(keyC) {
		t.Fatal("new keyC after hitting maxSize should be allowed")
	}

	// Forget allows immediate retry (used when DB write fails).
	d.forget(keyC)
	if !d.allow(keyC) {
		t.Fatal("keyC should be allowed again after forget")
	}

	// Advance past TTL.
	now = now.Add(31 * time.Minute)
	if !d.allow(keyA) {
		t.Fatal("keyA should be allowed again after TTL expires")
	}
}

func TestStripPublicEventSecretsClearsAnalytics(t *testing.T) {
	e := models.Event{
		Title:            "Kajian",
		TicketHolderInfo: "Rahasia",
		PageViews:        42,
		ConversionRate:   23.8,
	}
	stripPublicEventSecrets(&e)
	if e.PageViews != 0 || e.ConversionRate != 0 {
		t.Fatalf("expected analytics cleared, got views=%d rate=%v", e.PageViews, e.ConversionRate)
	}
	if e.TicketHolderInfo != "" {
		t.Fatalf("expected ticket holder info cleared, got %q", e.TicketHolderInfo)
	}
}
