package web

import (
	"cmp"
	"html"
	"strings"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib/siteimage"
)

const manifestPath = "/site.webmanifest"

// iconFile is the image behind every site icon: the uploaded icon, else the
// logo, else "" for an installation that set neither.
func iconFile(site Site) string {
	return cmp.Or(site.IconFile, site.LogoFile)
}

// brandTags returns the head tags for the uploaded logo and icon. It is empty
// when neither is set, which leaves the head of older installations unchanged.
func brandTags(site Site) string {
	var b strings.Builder
	if logo := siteimage.URL(site.LogoFile); logo != "" {
		// The SPA shows this logo before its first API answer (see site-head.ts).
		writeMeta(&b, "name", "site-logo", logo)
	}
	file := iconFile(site)
	if siteimage.URL(file) == "" {
		return b.String()
	}
	icon := html.EscapeString(siteimage.URLPrefix + siteimage.IconFile(file, siteimage.IconSmall))
	b.WriteString(`<link rel="icon" href="` + icon + `">`)
	b.WriteString(`<link rel="apple-touch-icon" href="` + icon + `">`)
	b.WriteString(`<link rel="manifest" href="` + manifestPath + `">`)
	return b.String()
}

type manifestIcon struct {
	Src   string `json:"src"`
	Sizes string `json:"sizes"`
	Type  string `json:"type"`
}

// Manifest serves the web app manifest that names the site and its icon on a
// phone's home screen. Without an uploaded image the SPA answers as before.
func Manifest(source PageSource) fiber.Handler {
	resolver := metaResolver{source: source}
	return func(c fiber.Ctx) error {
		site := resolver.loadSite(c.Context())
		file := iconFile(site)
		if siteimage.URL(file) == "" {
			return c.Next()
		}
		return c.JSON(fiber.Map{
			"name":       site.AppName,
			"short_name": site.AppName,
			"lang":       "id",
			"start_url":  "/",
			"display":    "browser",
			"icons":      manifestIcons(file),
		}, "application/manifest+json")
	}
}

func manifestIcons(file string) []manifestIcon {
	if strings.HasSuffix(file, ".webp") {
		return []manifestIcon{{Src: siteimage.URL(file), Sizes: "any", Type: "image/webp"}}
	}
	icons := make([]manifestIcon, 0, 2)
	for _, side := range []string{siteimage.IconSmall, siteimage.IconLarge} {
		icons = append(icons, manifestIcon{
			Src:   siteimage.URLPrefix + siteimage.IconFile(file, side),
			Sizes: side + "x" + side,
			Type:  "image/png",
		})
	}
	return icons
}
