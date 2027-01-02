package web

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib/storefront"
	"eventin/internal/models"
)

type sitePages struct {
	fakePages
	site Site
	err  error
}

func (p sitePages) PublicSite(context.Context) (Site, error) {
	if p.err != nil {
		return Site{}, p.err
	}
	return p.site, nil
}

func (p sitePages) PublicEvent(ctx context.Context, slug string) (models.Event, error) {
	return p.fakePages.PublicEvent(ctx, slug)
}

func (p sitePages) PublicSeries(ctx context.Context, slug string) (models.PublicSeriesDetail, error) {
	return p.fakePages.PublicSeries(ctx, slug)
}

func getShellWith(t *testing.T, source PageSource, path string) (int, string) {
	t.Helper()
	handler, err := newHandler(fstest.MapFS{indexFile: {Data: []byte(testIndex)}}, metaResolver{origin: testOrigin, source: source})
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}
	app := fiber.New()
	app.Use(handler)
	res, err := app.Test(newRequest(t, path))
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("GET %s: read body: %v", path, err)
	}
	return res.StatusCode, string(body)
}

func TestDefaultSiteProducesExactPreviousHTML(t *testing.T) {
	status, body := getShellWith(t, sitePages{site: Site{Storefront: storefront.Default()}}, "/")
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	want := `<!doctype html><html lang="id" data-theme="x"><head><meta charset="UTF-8" />` +
		`<title>Agenda acara · Eventin</title>` +
		`<meta name="description" content="Agenda kajian dan acara terbuka. Lihat jadwal, tempat, lalu daftar secara daring.">` +
		`<link rel="canonical" href="https://eventin.test/">` +
		`<meta property="og:site_name" content="Eventin">` +
		`<meta property="og:locale" content="id_ID">` +
		`<meta property="og:title" content="Agenda acara · Eventin">` +
		`<meta property="og:type" content="website">` +
		`<meta property="og:description" content="Agenda kajian dan acara terbuka. Lihat jadwal, tempat, lalu daftar secara daring.">` +
		`<meta property="og:url" content="https://eventin.test/">` +
		`<meta property="og:image" content="https://eventin.test/mosque.webp">` +
		`<meta property="og:image:alt" content="Agenda acara · Eventin">` +
		`<meta name="twitter:card" content="summary_large_image">` +
		`</head><body><div id="root"></div></body></html>`
	if body != want {
		t.Fatalf("unexpected default HTML\ngot:  %s\nwant: %s", body, want)
	}
}

func TestLivePaletteInjectsOneStyleTagOnPublicAndGenericRoutes(t *testing.T) {
	cfg := storefront.Config{
		SchemaVersion: storefront.SchemaVersion,
		Theme: map[string]string{
			"background":   "#f6f9fc",
			"primary":      "#1d5f8a",
			"primary_deep": "#123c58",
			"accent":       "#e3eff8",
		},
	}
	src := sitePages{site: Site{AppName: "Masjid Al-Falah", Storefront: cfg}}
	wantStyle := "<style>" + storefront.CSS(cfg) + "</style>"

	for _, path := range []string{"/", "/e/kajian", "/s/tafsir", "/embed/agenda", "/sign-in"} {
		status, body := getShellWith(t, src, path)
		if status != http.StatusOK {
			t.Errorf("GET %s: status %d, want 200", path, status)
		}
		if strings.Count(body, "<style>") != 1 || strings.Count(body, "</style>") != 1 {
			t.Errorf("GET %s: want exactly one <style> tag\n%s", path, body)
		}
		headEnd := strings.Index(body, "</head>")
		stylePos := strings.Index(body, wantStyle)
		if stylePos < 0 || stylePos > headEnd {
			t.Errorf("GET %s: style tag missing or outside <head>\n%s", path, body)
		}
		assertContains(t, body, "html .light-scope{", "--primary:#1d5f8a;", "--primary-deep:#123c58;", "--accent:#e3eff8;")
	}
}

func TestSEOPrecedenceAndOrganizerFallback(t *testing.T) {
	t.Run("storefront SEO overrides organizer", func(t *testing.T) {
		src := sitePages{site: Site{
			AppName:     "Masjid Al-Falah",
			Description: "Deskripsi penyelenggara.",
			Storefront: storefront.Config{
				SchemaVersion: storefront.SchemaVersion,
				Theme:         map[string]string{},
				SEO: storefront.SEO{
					Title:       "Kajian Rutin Al-Falah",
					Description: "Deskripsi SEO khusus.",
				},
			},
		}}
		_, home := getShellWith(t, src, "/")
		assertContains(t, home,
			`<title>Kajian Rutin Al-Falah</title>`,
			`<meta name="description" content="Deskripsi SEO khusus.">`,
			`<meta property="og:site_name" content="Masjid Al-Falah">`,
		)
		assertExcludes(t, home, "<style>", "Deskripsi penyelenggara.")

		_, event := getShellWith(t, src, "/e/kajian")
		assertContains(t, event, `· Masjid Al-Falah</title>`, `<meta property="og:site_name" content="Masjid Al-Falah">`)
		assertExcludes(t, event, "Deskripsi SEO khusus.")

		_, series := getShellWith(t, src, "/s/tafsir")
		assertContains(t, series, `<title>Tafsir Juz Amma · Masjid Al-Falah</title>`)
		assertExcludes(t, series, "Deskripsi SEO khusus.")

		_, signIn := getShellWith(t, src, "/sign-in")
		assertContains(t, signIn, `<title>Masjid Al-Falah</title>`, `<meta name="description" content="Deskripsi SEO khusus.">`)
	})

	t.Run("organizer description used when SEO empty and truncated to 200 runes", func(t *testing.T) {
		longDesc := strings.Repeat("agenda ", 60)
		src := sitePages{site: Site{
			AppName:     "Majelis Ilmu",
			Description: longDesc,
			Storefront:  storefront.Default(),
		}}
		_, home := getShellWith(t, src, "/")
		wantDesc := truncate(longDesc)
		assertContains(t, home,
			`<title>Agenda acara · Majelis Ilmu</title>`,
			`<meta name="description" content="`+wantDesc+`">`,
		)
		_, signIn := getShellWith(t, src, "/sign-in")
		assertContains(t, signIn, `<meta name="description" content="`+wantDesc+`">`)
	})
}

func TestSiteAndSEOValuesAreEscaped(t *testing.T) {
	poison := `"><script>alert(1)</script>`
	src := sitePages{site: Site{
		AppName:     "Masjid " + poison,
		Description: "Desk " + poison,
		Storefront: storefront.Config{
			SchemaVersion: storefront.SchemaVersion,
			Theme:         map[string]string{},
			SEO: storefront.SEO{
				Title:       "Judul " + poison,
				Description: "SEO " + poison,
			},
		},
	}}
	_, home := getShellWith(t, src, "/")
	assertExcludes(t, home, "<script>", `"><script>`)
	assertContains(t, home,
		`<title>Judul &#34;&gt;&lt;script&gt;alert(1)&lt;/script&gt;</title>`,
		`<meta name="description" content="SEO &#34;&gt;&lt;script&gt;alert(1)&lt;/script&gt;">`,
		`<meta property="og:site_name" content="Masjid &#34;&gt;&lt;script&gt;alert(1)&lt;/script&gt;">`,
	)

	_, signIn := getShellWith(t, src, "/sign-in")
	assertExcludes(t, signIn, "<script>", `"><script>`)
	assertContains(t, signIn, `<title>Masjid &#34;&gt;&lt;script&gt;alert(1)&lt;/script&gt;</title>`)
}

func TestPublicSiteErrorFallsBackToDefaultAndLogs(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	status, body := getShellWith(t, sitePages{err: errors.New("db down")}, "/")
	if status != http.StatusOK {
		t.Fatalf("status %d, want 200", status)
	}
	assertExcludes(t, body, "<style>")
	assertContains(t, body, `<title>Agenda acara · Eventin</title>`)
	if !strings.Contains(buf.String(), "db down") {
		t.Fatalf("expected error to be logged, got %q", buf.String())
	}
}

func TestPrivateAndMissingPagesPreserveNoIndexAnd404WithLiveTheme(t *testing.T) {
	cfg := storefront.Config{
		SchemaVersion: storefront.SchemaVersion,
		Theme:         map[string]string{"primary": "#1d5f8a"},
	}
	src := sitePages{site: Site{AppName: "Masjid Biru", Storefront: cfg}}

	status, priv := getShellWith(t, src, "/e/rahasia")
	if status != http.StatusOK {
		t.Fatalf("private status %d, want 200", status)
	}
	assertContains(t, priv, "noindex", `<title>Masjid Biru</title>`, "--primary:#1d5f8a;")
	assertExcludes(t, priv, "Rapat", "Ruang Direksi", "canonical")

	status, missing := getShellWith(t, src, "/e/tidak-ada")
	if status != http.StatusNotFound {
		t.Fatalf("missing status %d, want 404", status)
	}
	assertContains(t, missing, "noindex", "--primary:#1d5f8a;")
	assertExcludes(t, missing, "canonical")
}

func TestLowContrastValidHexConfigStillRenders(t *testing.T) {
	raw := []byte(`{"schema_version":1,"theme":{"primary":"#ffff00"},"seo":{}}`)
	cfg, err := storefront.Load(raw)
	if err != nil {
		t.Fatalf("storefront.Load unexpectedly rejected valid hex: %v", err)
	}
	src := sitePages{site: Site{Storefront: cfg}}
	status, body := getShellWith(t, src, "/")
	if status != http.StatusOK {
		t.Fatalf("status %d, want 200", status)
	}
	assertContains(t, body, "<style>html .light-scope{", "--primary:#ffff00;")
}

func TestEmbedAgendaSharesHomeTitleButStaysNoindex(t *testing.T) {
	for _, tc := range []struct{ name, seoTitle, want string }{
		{"fallback", "", "Agenda acara · Majelis Ilmu"},
		{"seo title", " Judul SEO ", "Judul SEO"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := storefront.Default()
			cfg.SEO.Title = tc.seoTitle
			src := sitePages{site: Site{AppName: "Majelis Ilmu", Storefront: cfg}}
			for _, path := range []string{"/", "/embed/agenda"} {
				_, body := getShellWith(t, src, path)
				assertContains(t, body, "<title>"+tc.want+"</title>", `<meta property="og:title" content="`+tc.want+`">`)
			}
			_, embed := getShellWith(t, src, "/embed/agenda")
			assertContains(t, embed, "noindex")
			assertExcludes(t, embed, "canonical", "og:url")
		})
	}
}
