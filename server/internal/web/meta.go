package web

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	_ "time/tzdata" // event timezones must resolve even on hosts without zoneinfo

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/eventcustom"
	"eventin/internal/models"
)

const (
	siteName        = "Eventin"
	siteDescription = "Agenda kajian dan acara terbuka. Lihat jadwal, tempat, lalu daftar secara daring."
	// fallbackImage ships in web/public, so every build has it at the site root.
	fallbackImage   = "/mosque.webp"
	maxDescription  = 200
	cancelledPrefix = "Dibatalkan · "
)

// PageSource reads the public records behind promotable SPA pages. It must
// return the same visibility as the public API: a 404 apperr for anything a
// visitor may not see.
type PageSource interface {
	PublicEvent(ctx context.Context, slug string) (models.Event, error)
	PublicSeries(ctx context.Context, slug string) (models.PublicSeriesDetail, error)
}

type metaResolver struct {
	origin string // trusted web origin, never the request Host
	source PageSource
}

// resolve picks the head for a cleaned SPA path. Only /, /e/:slug and
// /s/:slug are promoted; every other client route stays generic and noindex.
func (r metaResolver) resolve(ctx context.Context, urlPath string) pageMeta {
	if urlPath == "/" {
		return r.home()
	}
	kind, slug, ok := splitPromotedPath(urlPath)
	if !ok {
		return r.generic(http.StatusOK)
	}
	if kind == "e" {
		return r.event(ctx, slug)
	}
	return r.series(ctx, slug)
}

func splitPromotedPath(urlPath string) (kind, slug string, ok bool) {
	parts := strings.Split(strings.TrimPrefix(urlPath, "/"), "/")
	if len(parts) != 2 || parts[1] == "" || (parts[0] != "e" && parts[0] != "s") {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func (r metaResolver) home() pageMeta {
	m := r.generic(http.StatusOK)
	m.title = "Agenda acara · " + siteName
	m.url = r.origin + "/"
	m.noIndex = false
	return m
}

func (r metaResolver) generic(status int) pageMeta {
	return pageMeta{
		title: siteName, description: siteDescription, image: r.origin + fallbackImage,
		ogType: "website", noIndex: true, status: status,
	}
}

// failure keeps private data out: a missing slug answers 404, any other error a
// generic page, both noindex.
func (r metaResolver) failure(err error) pageMeta {
	if status, _ := apperr.From(err); status == http.StatusNotFound {
		return r.generic(http.StatusNotFound)
	}
	return r.generic(http.StatusOK)
}

func (r metaResolver) event(ctx context.Context, slug string) pageMeta {
	e, err := r.source.PublicEvent(ctx, slug)
	if err != nil {
		return r.failure(err)
	}
	if e.IsPrivate {
		return r.generic(http.StatusOK)
	}
	m := pageMeta{
		title:       e.Title + " · " + siteName,
		description: truncate(eventSummary(e)),
		url:         r.origin + "/e/" + e.Slug,
		image:       r.origin + fallbackImage,
		ogType:      "article",
		noIndex:     e.Status == models.EventStatusCancelled,
		status:      http.StatusOK,
	}
	if banner := eventcustom.BannerURL(e.BannerFile); banner != "" {
		m.image = r.origin + banner
	}
	if e.Status == models.EventStatusCancelled {
		m.description = cancelledPrefix + m.description
	}
	return m
}

func (r metaResolver) series(ctx context.Context, slug string) pageMeta {
	s, err := r.source.PublicSeries(ctx, slug)
	if err != nil {
		return r.failure(err)
	}
	description := strings.TrimSpace(s.Description)
	if description == "" {
		description = fmt.Sprintf("Seri kajian %s: %d pertemuan.", s.Title, len(s.Meetings))
	}
	return pageMeta{
		title: s.Title + " · " + siteName, description: truncate(description),
		url: r.origin + "/s/" + s.Slug, image: r.origin + fallbackImage,
		ogType: "website", status: http.StatusOK,
	}
}

// eventSummary mirrors the storefront schedule line: date · time zone · place · speaker.
func eventSummary(e models.Event) string {
	parts := []string{formatSchedule(e.StartsAt, e.Timezone), e.Location, e.Speaker}
	kept := parts[:0]
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			kept = append(kept, strings.TrimSpace(p))
		}
	}
	return strings.Join(kept, " · ")
}

var (
	indonesianDays   = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	indonesianMonths = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
)

func formatSchedule(at time.Time, timezone string) string {
	if loc, err := time.LoadLocation(timezone); err == nil {
		at = at.In(loc)
	}
	return fmt.Sprintf("%s, %d %s %d · %s %s", indonesianDays[at.Weekday()], at.Day(),
		indonesianMonths[at.Month()-1], at.Year(), at.Format("15.04"), at.Format("MST"))
}

func truncate(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	runes := []rune(s)
	if len(runes) <= maxDescription {
		return s
	}
	return strings.TrimSpace(string(runes[:maxDescription-1])) + "…"
}
