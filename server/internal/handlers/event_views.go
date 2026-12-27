package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
)

const (
	pageViewDedupeTTL        = 30 * time.Minute
	pageViewDedupeMaxEntries = 50_000
)

type pageViewDedupe struct {
	mu      sync.Mutex
	ttl     time.Duration
	maxSize int
	now     func() time.Time
	seen    map[string]time.Time
}

func newPageViewDedupe(ttl time.Duration, maxSize int, now func() time.Time) *pageViewDedupe {
	return &pageViewDedupe{
		ttl:     ttl,
		maxSize: maxSize,
		now:     now,
		seen:    make(map[string]time.Time),
	}
}

func pageViewKey(ip, slug string, at time.Time) string {
	day := at.UTC().Format("2006-01-02")
	sum := sha256.Sum256([]byte(day + "\x00" + slug + "\x00" + ip))
	return hex.EncodeToString(sum[:])
}

func (d *pageViewDedupe) allow(key string) bool {
	now := d.now()
	d.mu.Lock()
	defer d.mu.Unlock()

	if expires, ok := d.seen[key]; ok && now.Before(expires) {
		return false
	}
	if len(d.seen) >= d.maxSize {
		d.evictExpiredLocked(now)
	}
	if len(d.seen) >= d.maxSize {
		clear(d.seen)
	}
	d.seen[key] = now.Add(d.ttl)
	return true
}

func (d *pageViewDedupe) evictExpiredLocked(now time.Time) {
	for k, expires := range d.seen {
		if !now.Before(expires) {
			delete(d.seen, k)
		}
	}
}

func (d *pageViewDedupe) forget(key string) {
	d.mu.Lock()
	delete(d.seen, key)
	d.mu.Unlock()
}

var defaultPageViewDedupe = newPageViewDedupe(pageViewDedupeTTL, pageViewDedupeMaxEntries, time.Now)

// calculateConversionRate computes registered / pageViews * 100 rounded to one decimal place.
func calculateConversionRate(registered int, pageViews int64) float64 {
	if registered <= 0 || pageViews <= 0 {
		return 0
	}
	rate := (float64(registered) / float64(pageViews)) * 100
	return math.Round(rate*10) / 10
}

// RecordPageView records a single daily aggregate view for a public event page.
// Duplicate requests from the same client and event within pageViewDedupeTTL are suppressed in memory;
// no raw IP, cookie, or visitor identifier is persisted to the database.
func (h *EventHandler) RecordPageView(c fiber.Ctx) error {
	slug := c.Params("slug")
	if slug == "" || len(slug) > 100 || !eventSlug.MatchString(slug) {
		return apperr.New(apperr.KindNotFound, "Acara tidak ditemukan.")
	}
	now := time.Now().UTC()
	key := pageViewKey(c.IP(), slug, now)
	if !defaultPageViewDedupe.allow(key) {
		return dtos.OK(c, fiber.Map{"recorded": false})
	}
	recorded, err := h.repo().RecordPageView(c.Context(), slug, now)
	if err != nil {
		defaultPageViewDedupe.forget(key)
		return err
	}
	if !recorded {
		defaultPageViewDedupe.forget(key)
		return apperr.New(apperr.KindNotFound, "Acara tidak ditemukan.")
	}
	return dtos.OK(c, fiber.Map{"recorded": true})
}
