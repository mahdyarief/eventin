package web

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

const (
	logoID = "123e4567-e89b-12d3-a456-426614174000"
	iconID = "223e4567-e89b-12d3-a456-426614174000"
)

type brandedPages struct {
	fakePages
	site Site
}

func (p brandedPages) PublicSite(context.Context) (Site, error) { return p.site, nil }

func TestHeadWithoutImagesIsUnchanged(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"/", "/e/kajian", "/s/tafsir", "/dashboard"} {
		_, body := getShell(t, path)
		for _, tag := range []string{"site-logo", "site-hero", `rel="icon"`, "apple-touch-icon", `rel="manifest"`} {
			if strings.Contains(body, tag) {
				t.Errorf("GET %s: head has %q without an uploaded image", path, tag)
			}
		}
	}
}

func TestBrandTags(t *testing.T) {
	t.Parallel()
	const media = `"/api/v1/media/site/`
	for _, tc := range []struct {
		name         string
		site         Site
		want, reject []string
	}{
		{"logo only derives the icon", Site{LogoFile: logoID + ".jpg"}, []string{
			`<meta name="site-logo" content=` + media + logoID + `.jpg">`,
			`<link rel="icon" href=` + media + logoID + `-192.png">`,
			`<link rel="apple-touch-icon" href=` + media + logoID + `-192.png">`,
			`<link rel="manifest" href="/site.webmanifest">`,
		}, nil},
		{"icon wins over the logo", Site{LogoFile: logoID + ".png", IconFile: iconID + ".png"},
			[]string{`<link rel="icon" href=` + media + iconID + `-192.png">`}, []string{logoID + "-192"}},
		{"icon without a logo", Site{IconFile: iconID + ".png"}, []string{iconID + "-192.png"}, []string{"site-logo"}},
		{"hero", Site{HeroFile: logoID + ".jpg"}, []string{`<meta name="site-hero" content=` + media + logoID + `.jpg">`}, []string{"icon"}},
		{"hidden hero", Site{HeroFile: logoID + ".jpg", HeroHidden: true}, []string{`<meta name="site-hero" content="none">`}, []string{logoID}},
		{"invalid names are dropped", Site{LogoFile: `"><script>`}, nil, []string{"<"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tags := brandTags(tc.site)
			assertContains(t, tags, tc.want...)
			for _, r := range tc.reject {
				if strings.Contains(tags, r) {
					t.Errorf("tags contain %q: %s", r, tags)
				}
			}
		})
	}
}

func TestManifest(t *testing.T) {
	t.Parallel()
	get := func(site Site) (int, string, []byte) {
		app := fiber.New()
		app.Get(manifestPath, Manifest(brandedPages{site: site}))
		res, err := app.Test(newRequest(t, manifestPath))
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, res.Header.Get("Content-Type"), body
	}

	if status, _, _ := get(Site{AppName: "Kajian Uji"}); status != fiber.StatusNotFound {
		t.Errorf("manifest without an image: status %d, want the next handler", status)
	}
	status, contentType, body := get(Site{AppName: "Kajian Uji", LogoFile: logoID + ".png"})
	var manifest struct {
		Name  string         `json:"name"`
		Icons []manifestIcon `json:"icons"`
	}
	if err := json.Unmarshal(body, &manifest); err != nil {
		t.Fatalf("manifest %q: %v", body, err)
	}
	if status != fiber.StatusOK || !strings.HasPrefix(contentType, "application/manifest+json") || manifest.Name != "Kajian Uji" {
		t.Fatalf("manifest: %d %q %+v", status, contentType, manifest)
	}
	if len(manifest.Icons) != 2 || manifest.Icons[1] != (manifestIcon{"/api/v1/media/site/" + logoID + "-512.png", "512x512", "image/png"}) {
		t.Fatalf("manifest icons: %+v", manifest.Icons)
	}
}
