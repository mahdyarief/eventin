package web

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"
)

type fakeSitemap struct {
	events, series []string
	err            error
}

func (f fakeSitemap) PublicEventSlugs(context.Context) ([]string, error) { return f.events, f.err }
func (f fakeSitemap) PublicSeriesSlugs(context.Context) ([]string, error) {
	return f.series, nil
}

func get(t *testing.T, app *fiber.App, path string) (int, string, func(string) string) {
	t.Helper()
	res, err := app.Test(newRequest(t, path))
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("GET %s: read body: %v", path, err)
	}
	return res.StatusCode, string(body), res.Header.Get
}

func TestRobotsListsRulesAndAbsoluteSitemap(t *testing.T) {
	t.Parallel()
	app := fiber.New()
	app.Get("/robots.txt", Robots(testOrigin+"/"))

	status, body, header := get(t, app, "/robots.txt")
	if status != fiber.StatusOK || !strings.HasPrefix(header("Content-Type"), "text/plain") {
		t.Fatalf("status %d, type %q", status, header("Content-Type"))
	}
	for _, want := range []string{"Allow: /e/", "Allow: /s/", "Disallow: /api/", "Disallow: /sign-in",
		"Disallow: /member", "Disallow: /events/", "Disallow: /system/", "Sitemap: " + testOrigin + "/sitemap.xml\n"} {
		if !strings.Contains(body, want) {
			t.Errorf("robots.txt lacks %q:\n%s", want, body)
		}
	}
	var openAPI []string
	for line := range strings.Lines(body) {
		if path, ok := strings.CutPrefix(strings.TrimSpace(line), "Allow: /api/"); ok {
			openAPI = append(openAPI, path)
		}
	}
	if want := []string{"v1/media/site/", "v1/media/events/"}; !slices.Equal(openAPI, want) {
		t.Errorf("API paths open to crawlers = %v, want only %v", openAPI, want)
	}
}

func TestSitemapListsPublicPagesEscaped(t *testing.T) {
	t.Parallel()
	app := fiber.New()
	app.Get("/sitemap.xml", Sitemap(testOrigin, fakeSitemap{
		events: []string{"kajian", `a&b<"c>`},
		series: []string{"tafsir"},
	}))

	status, body, header := get(t, app, "/sitemap.xml")
	if status != fiber.StatusOK || !strings.Contains(header("Content-Type"), "xml") {
		t.Fatalf("status %d, type %q", status, header("Content-Type"))
	}
	for _, want := range []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`,
		"<loc>" + testOrigin + "/</loc>",
		"<loc>" + testOrigin + "/privasi</loc>",
		"<loc>" + testOrigin + "/ketentuan</loc>",
		"<loc>" + testOrigin + "/e/kajian</loc>",
		"<loc>" + testOrigin + "/e/a&amp;b%3C%22c%3E</loc>",
		"<loc>" + testOrigin + "/s/tafsir</loc>",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("sitemap lacks %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "a&b") {
		t.Errorf("sitemap has an unescaped ampersand:\n%s", body)
	}
}

func TestSitemapFailsClosed(t *testing.T) {
	t.Parallel()
	app := fiber.New()
	app.Get("/sitemap.xml", Sitemap(testOrigin, fakeSitemap{err: errors.New("db down")}))

	if status, _, _ := get(t, app, "/sitemap.xml"); status != fiber.StatusInternalServerError {
		t.Errorf("status %d, want 500", status)
	}
}

func TestOnlyEmbedAgendaMayBeFramed(t *testing.T) {
	t.Parallel()
	handler, err := newHandler(fstest.MapFS{indexFile: {Data: []byte(testIndex)}}, metaResolver{origin: testOrigin, source: fakePages{}})
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}
	app := fiber.New()
	app.Use(helmet.New())
	app.Use(handler)

	_, _, header := get(t, app, "/embed/agenda")
	if header("Content-Security-Policy") != "frame-ancestors *" || header("X-Frame-Options") != "" {
		t.Errorf("/embed/agenda: CSP %q, X-Frame-Options %q", header("Content-Security-Policy"), header("X-Frame-Options"))
	}
	for _, path := range []string{"/", "/embed", "/embed/agenda/x", "/e/kajian"} {
		_, _, header := get(t, app, path)
		if header("X-Frame-Options") != "SAMEORIGIN" || header("Content-Security-Policy") != "" {
			t.Errorf("%s: CSP %q, X-Frame-Options %q", path, header("Content-Security-Policy"), header("X-Frame-Options"))
		}
	}
}
