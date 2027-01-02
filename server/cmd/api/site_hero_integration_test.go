package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"net/http"
	"strings"
	"testing"
)

const siteHeroPath = "/api/v1/organizer/hero"

// assertSiteHero covers the home page picture from upload to hidden and back to
// the default, and leaves the site without one.
func assertSiteHero(t *testing.T, env *apiKeyTestEnv, super []string) {
	t.Helper()
	const defaultImage = `content="http://localhost:8080/mosque.webp"`
	var photo bytes.Buffer
	if err := jpeg.Encode(&photo, image.NewGray(image.Rect(0, 0, 800, 400)), nil); err != nil {
		t.Fatal(err)
	}
	hide := func(hidden bool, want int, headers ...string) map[string]any {
		t.Helper()
		status, out := env.call(env.server, http.MethodPut, siteHeroPath, map[string]any{"hidden": hidden}, headers...)
		if status != want {
			t.Fatalf("hidden=%v: %d %v, want %d", hidden, status, out, want)
		}
		data, _ := out["data"].(map[string]any)
		return data
	}

	hide(true, http.StatusUnauthorized)
	if status, _ := uploadSiteImage(t, env.server, siteHeroPath, photo.Bytes()); status != http.StatusUnauthorized {
		t.Fatalf("anonymous hero upload: %d", status)
	}
	if status, out := uploadSiteImage(t, env.server, siteHeroPath, testLogoPNG(t), super...); status != http.StatusBadRequest {
		t.Fatalf("tiny hero: %d %v, want 400", status, out)
	}
	if status, out := env.call(env.server, http.MethodPut, siteHeroPath, map[string]any{}, super...); status != http.StatusBadRequest {
		t.Fatalf("no value: %d %v, want 400", status, out)
	}

	hide(true, http.StatusOK, super...)
	if html := fetchRootHTML(t, env.server); !strings.Contains(html, `name="site-hero" content="none"`) || strings.Contains(html, "mosque.webp") {
		t.Errorf("hidden hero: %s", html)
	}
	status, out := uploadSiteImage(t, env.server, siteHeroPath, photo.Bytes(), super...)
	if status != http.StatusOK {
		t.Fatalf("upload hero: %d %v", status, out)
	}
	data := out["data"].(map[string]any)
	heroURL := data["hero_url"].(string)
	if data["hero_hidden"] != false || data["logo_url"] == "" {
		t.Errorf("a new hero must be shown and keep the logo: %v", data)
	}
	html := fetchRootHTML(t, env.server)
	for _, want := range []string{`name="site-hero" content="` + heroURL + `"`, `property="og:image" content="`} {
		if !strings.Contains(html, want) {
			t.Errorf("head misses %q", want)
		}
	}
	if !strings.Contains(html, heroURL+`"><meta property="og:image:alt"`) || strings.Contains(html, defaultImage) {
		t.Errorf("link preview does not use the hero: %s", html)
	}
	if hidden := hide(true, http.StatusOK, super...); hidden["hero_url"] != heroURL {
		t.Errorf("hiding dropped the file: %v", hidden)
	}
	hide(false, http.StatusOK, super...)
	if status, out := env.call(env.server, http.MethodDelete, siteHeroPath, nil, super...); status != http.StatusOK {
		t.Fatalf("delete hero: %d %v", status, out)
	}
	if status, _ := env.call(env.server, http.MethodGet, heroURL, nil); status != http.StatusNotFound {
		t.Errorf("deleted hero still served: %d", status)
	}

	// Hidden twice by PUT; shown again once by the upload and once by PUT.
	for _, tc := range []struct{ before, after string }{{"false", "true"}, {"true", "false"}} {
		var changes int
		if err := env.db.QueryRowContext(t.Context(), `
			SELECT count(*) FROM access_audit_logs
			WHERE action = 'organizer.update' AND before->>'hero_hidden' = $1 AND after->>'hero_hidden' = $2`, tc.before, tc.after).Scan(&changes); err != nil {
			t.Fatal(err)
		}
		if changes != 2 {
			t.Errorf("hero_hidden %s to %s audited %d times, want 2", tc.before, tc.after, changes)
		}
	}
}
