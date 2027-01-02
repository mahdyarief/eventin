package web

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	_ "time/tzdata" // event timezones must resolve even on hosts without zoneinfo

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/eventcustom"
	"eventin/internal/lib/eventdate"
	"eventin/internal/lib/storefront"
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

// Site carries the published organizer identity and storefront config injected
// into the SPA shell head.
type Site struct {
	AppName     string            // organizer.app_name; kosong → "Eventin"
	Description string            // organizer.description
	LogoFile    string            // organizer.logo_file; kosong → logo bawaan
	IconFile    string            // organizer.icon_file; kosong → turunan logo
	HeroFile    string            // organizer.hero_file; kosong → gambar bawaan
	HeroHidden  bool              // organizer.hero_hidden; beranda tanpa gambar
	Storefront  storefront.Config // Default() bila belum ada yang tayang
}

// PageSource reads the public records behind promotable SPA pages. It must
// return the same visibility as the public API: a 404 apperr for anything a
// visitor may not see.
type PageSource interface {
	PublicEvent(ctx context.Context, slug string) (models.Event, error)
	PublicSeries(ctx context.Context, slug string) (models.PublicSeriesDetail, error)
	PublicSite(ctx context.Context) (Site, error)
}

type metaResolver struct {
	origin string // trusted web origin, never the request Host
	source PageSource
}

// resolve picks the head for a cleaned SPA path. Only /, /e/:slug and
// /s/:slug are promoted; every other client route stays generic and noindex.
// The agenda widget shows the same agenda as /, so it shares that title.
func (r metaResolver) resolve(ctx context.Context, urlPath string) pageMeta {
	site := r.loadSite(ctx)
	if urlPath == "/" {
		return r.home(site)
	}
	if urlPath == embedAgendaPath {
		m := r.generic(site, http.StatusOK)
		m.title = homeTitle(site)
		return m
	}
	kind, slug, ok := splitPromotedPath(urlPath)
	if !ok {
		return r.generic(site, http.StatusOK)
	}
	if kind == "e" {
		return r.event(ctx, site, slug)
	}
	return r.series(ctx, site, slug)
}

func (r metaResolver) loadSite(ctx context.Context) Site {
	fallback := Site{
		AppName:    siteName,
		Storefront: storefront.Default(),
	}
	if r.source == nil {
		return fallback
	}
	site, err := r.source.PublicSite(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "load public site failed", "err", err)
		return fallback
	}
	site.AppName = strings.TrimSpace(site.AppName)
	if site.AppName == "" {
		site.AppName = siteName
	}
	site.Description = strings.TrimSpace(site.Description)
	return site
}

func siteDescriptionFor(site Site) string {
	if s := strings.TrimSpace(site.Storefront.SEO.Description); s != "" {
		return truncate(s)
	}
	if s := strings.TrimSpace(site.Description); s != "" {
		return truncate(s)
	}
	return siteDescription
}

func splitPromotedPath(urlPath string) (kind, slug string, ok bool) {
	parts := strings.Split(strings.TrimPrefix(urlPath, "/"), "/")
	if len(parts) != 2 || parts[1] == "" || (parts[0] != "e" && parts[0] != "s") {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// homeTitle is mirrored in the browser by web/src/lib/home-title.ts.
func homeTitle(site Site) string {
	if title := strings.TrimSpace(site.Storefront.SEO.Title); title != "" {
		return title
	}
	return "Agenda acara · " + site.AppName
}

func (r metaResolver) home(site Site) pageMeta {
	m := r.generic(site, http.StatusOK)
	m.title = homeTitle(site)
	m.url = r.origin + "/"
	m.noIndex = false
	return m
}

func (r metaResolver) generic(site Site, status int) pageMeta {
	return pageMeta{
		siteName:    site.AppName,
		title:       site.AppName,
		description: siteDescriptionFor(site),
		image:       r.shareImage(site),
		ogType:      "website",
		style:       storefront.CSS(site.Storefront),
		brand:       brandTags(site),
		noIndex:     true,
		status:      status,
	}
}

// failure keeps private data out: a missing slug answers 404, any other error a
// generic page, both noindex.
func (r metaResolver) failure(site Site, err error) pageMeta {
	if status, _ := apperr.From(err); status == http.StatusNotFound {
		return r.generic(site, http.StatusNotFound)
	}
	return r.generic(site, http.StatusOK)
}

func (r metaResolver) event(ctx context.Context, site Site, slug string) pageMeta {
	e, err := r.source.PublicEvent(ctx, slug)
	if err != nil {
		return r.failure(site, err)
	}
	if e.IsPrivate {
		return r.generic(site, http.StatusOK)
	}
	m := pageMeta{
		siteName:    site.AppName,
		title:       e.Title + " · " + site.AppName,
		description: truncate(eventSummary(e)),
		url:         r.origin + "/e/" + e.Slug,
		image:       r.shareImage(site),
		ogType:      "article",
		style:       storefront.CSS(site.Storefront),
		brand:       brandTags(site),
		noIndex:     e.Status == models.EventStatusCancelled,
		status:      http.StatusOK,
	}
	if banner := eventcustom.BannerURL(e.BannerFile); banner != "" {
		m.image = sharedImage{url: r.origin + banner, large: true}
	}
	if e.Status == models.EventStatusCancelled {
		m.description = cancelledPrefix + m.description
	}
	return m
}

func (r metaResolver) series(ctx context.Context, site Site, slug string) pageMeta {
	s, err := r.source.PublicSeries(ctx, slug)
	if err != nil {
		return r.failure(site, err)
	}
	description := strings.TrimSpace(s.Description)
	if description == "" {
		description = fmt.Sprintf("Seri kajian %s: %d pertemuan.", s.Title, len(s.Meetings))
	}
	return pageMeta{
		siteName:    site.AppName,
		title:       s.Title + " · " + site.AppName,
		description: truncate(description),
		url:         r.origin + "/s/" + s.Slug,
		image:       r.shareImage(site),
		ogType:      "website",
		style:       storefront.CSS(site.Storefront),
		brand:       brandTags(site),
		status:      http.StatusOK,
	}
}

// eventSummary mirrors the storefront schedule line: date · time zone · place · speaker.
func eventSummary(e models.Event) string {
	parts := []string{eventdate.Format(e.StartsAt, e.Timezone, e.HijriDate, e.EndTimeLabel), e.Location, e.Speaker}
	kept := parts[:0]
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			kept = append(kept, strings.TrimSpace(p))
		}
	}
	return strings.Join(kept, " · ")
}

func truncate(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	runes := []rune(s)
	if len(runes) <= maxDescription {
		return s
	}
	return strings.TrimSpace(string(runes[:maxDescription-1])) + "…"
}
