package web

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/storefront"
	"eventin/internal/models"
)

const (
	testOrigin = "https://eventin.test"
	testIndex  = `<!doctype html><html lang="en" data-theme="x"><head><meta charset="UTF-8" /><title>Eventin</title></head><body><div id="root"></div></body></html>`
	banner     = "123e4567-e89b-12d3-a456-426614174000.webp"
)

// fakePages serves fixed public records without a database.
type fakePages struct{}

func (fakePages) PublicEvent(_ context.Context, slug string) (models.Event, error) {
	starts := time.Date(2027, 1, 3, 12, 30, 0, 0, time.UTC) // Sunday 19.30 WIB
	switch slug {
	case "kajian":
		return models.Event{Slug: slug, Title: `Tafsir <script>alert("x")</script> & Fiqih`, Location: `Masjid "Al-Ikhlas"`,
			Speaker: "Ustadz A", StartsAt: starts, Timezone: "Asia/Jakarta", Status: models.EventStatusPublished, BannerFile: banner}, nil
	case "rahasia":
		return models.Event{Slug: slug, Title: "Rapat Internal Rahasia", Location: "Ruang Direksi", IsPrivate: true,
			StartsAt: starts, Timezone: "Asia/Jakarta", Status: models.EventStatusPublished}, nil
	case "batal":
		return models.Event{Slug: slug, Title: "Kajian Batal", StartsAt: starts, Timezone: "Asia/Jakarta", Status: models.EventStatusCancelled}, nil
	case "rusak":
		return models.Event{}, context.DeadlineExceeded
	}
	return models.Event{}, apperr.New(apperr.KindNotFound, "Acara tidak ditemukan.")
}

func (fakePages) PublicSeries(_ context.Context, slug string) (models.PublicSeriesDetail, error) {
	if slug != "tafsir" {
		return models.PublicSeriesDetail{}, apperr.New(apperr.KindNotFound, "Seri kajian tidak ditemukan.")
	}
	return models.PublicSeriesDetail{Slug: slug, Title: "Tafsir Juz Amma", Meetings: make([]models.PublicSeriesMeeting, 3)}, nil
}

func (fakePages) PublicSite(context.Context) (Site, error) {
	return Site{Storefront: storefront.Default()}, nil
}

func getShell(t *testing.T, path string) (int, string) {
	t.Helper()
	handler, err := newHandler(fstest.MapFS{indexFile: {Data: []byte(testIndex)}}, metaResolver{origin: testOrigin, source: fakePages{}})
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

func assertContains(t *testing.T, body string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(body, w) {
			t.Errorf("body misses %q\n%s", w, body)
		}
	}
}

func assertExcludes(t *testing.T, body string, unwanted ...string) {
	t.Helper()
	for _, u := range unwanted {
		if strings.Contains(body, u) {
			t.Errorf("body must not contain %q\n%s", u, body)
		}
	}
}

func TestShellHeadForHome(t *testing.T) {
	status, body := getShell(t, "/")
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	assertContains(t, body, `<html lang="id" data-theme="x">`, `<title>Agenda acara · Eventin</title>`,
		`<link rel="canonical" href="https://eventin.test/">`, `<meta property="og:url" content="https://eventin.test/">`,
		`<meta property="og:image" content="https://eventin.test/mosque.webp">`, `<div id="root"></div>`)
	assertExcludes(t, body, "noindex", `lang="en"`)
	if strings.Count(body, "<title>") != 1 {
		t.Error("want exactly one <title>")
	}
}

func TestShellHeadForPublicEventEscapesContent(t *testing.T) {
	status, body := getShell(t, "/e/kajian")
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	assertContains(t, body,
		`<title>Tafsir &lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt; &amp; Fiqih · Eventin</title>`,
		`<meta property="og:title" content="Tafsir &lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt; &amp; Fiqih · Eventin">`,
		`<meta property="og:type" content="article">`,
		`<meta property="og:url" content="https://eventin.test/e/kajian">`,
		`<link rel="canonical" href="https://eventin.test/e/kajian">`,
		`<meta property="og:image" content="https://eventin.test/api/v1/media/events/`+banner+`">`,
		`content="Ahad, 3 Januari 2027 · 19.30 WIB · Masjid &#34;Al-Ikhlas&#34; · Ustadz A"`)
	assertExcludes(t, body, "<script>", "noindex")
}

func TestShellHeadHidesPrivateEvent(t *testing.T) {
	status, body := getShell(t, "/e/rahasia")
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	assertContains(t, body, `<meta name="robots" content="noindex, nofollow">`, `<title>Eventin</title>`)
	assertExcludes(t, body, "Rapat", "Ruang Direksi", "rahasia", "canonical", "og:url")
}

func TestShellHeadMissingPagesAre404NoIndex(t *testing.T) {
	for _, path := range []string{"/e/tidak-ada", "/s/tidak-ada"} {
		status, body := getShell(t, path)
		if status != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", path, status)
		}
		assertContains(t, body, "noindex", `<div id="root"></div>`)
		assertExcludes(t, body, "canonical")
	}
}

func TestShellHeadLookupErrorStaysGeneric(t *testing.T) {
	status, body := getShell(t, "/e/rusak")
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	assertContains(t, body, "noindex", `<title>Eventin</title>`)
}

func TestShellHeadCancelledEventIsNoIndex(t *testing.T) {
	_, body := getShell(t, "/e/batal")
	assertContains(t, body, "noindex", `content="Dibatalkan · Ahad, 3 Januari 2027`)
}

func TestShellHeadForPublicSeries(t *testing.T) {
	_, body := getShell(t, "/s/tafsir")
	assertContains(t, body, `<title>Tafsir Juz Amma · Eventin</title>`,
		`<link rel="canonical" href="https://eventin.test/s/tafsir">`,
		`<meta name="description" content="Seri kajian Tafsir Juz Amma: 3 pertemuan.">`)
	assertExcludes(t, body, "noindex")
}

func TestShellHeadOtherRoutesAreNoIndex(t *testing.T) {
	for _, path := range []string{"/dashboard", "/e/kajian/tiket", "/master/categories"} {
		status, body := getShell(t, path)
		if status != http.StatusOK {
			t.Errorf("GET %s: status %d", path, status)
		}
		assertContains(t, body, "noindex", `<title>Eventin</title>`)
		assertExcludes(t, body, "Tafsir", "canonical")
	}
}

func TestTruncateDescription(t *testing.T) {
	got := truncate(strings.Repeat("kata ", 100))
	if n := len([]rune(got)); n > maxDescription || !strings.HasSuffix(got, "…") {
		t.Fatalf("truncate() = %d runes %q", n, got)
	}
}
