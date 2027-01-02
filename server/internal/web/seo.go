package web

import (
	"context"
	"encoding/xml"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib/eventcustom"
	"eventin/internal/lib/siteimage"
)

// SitemapSource lists the slugs a crawler may index. It must apply the public
// visibility rules: no private, draft or auto-hidden records.
type SitemapSource interface {
	PublicEventSlugs(ctx context.Context) ([]string, error)
	PublicSeriesSlugs(ctx context.Context) ([]string, error)
}

// staticPages are the indexable client routes that need no database lookup.
var staticPages = []string{"/", "/privasi", "/ketentuan"}

// Robots serves robots.txt: public pages are crawlable, account and admin
// areas are not. origin is the trusted public web origin.
func Robots(origin string) fiber.Handler {
	body := strings.Join([]string{
		"User-agent: *",
		"Allow: /",
		"Allow: /e/",
		"Allow: /s/",
		// Link previews point at these pictures; crawlers such as Twitterbot obey
		// robots.txt. The rest of the API stays closed.
		"Allow: " + siteimage.URLPrefix,
		"Allow: " + eventcustom.BannerURLPrefix,
		"Disallow: /api/",
		"Disallow: /sign-in",
		"Disallow: /member",
		"Disallow: /events/",
		"Disallow: /system/",
		"",
		"Sitemap: " + strings.TrimSuffix(origin, "/") + "/sitemap.xml",
		"",
	}, "\n")
	return func(c fiber.Ctx) error {
		return c.Type("txt", "utf-8").SendString(body)
	}
}

type urlSet struct {
	XMLName xml.Name     `xml:"urlset"`
	XMLNS   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc string `xml:"loc"`
}

// Sitemap serves sitemap.xml built from the static pages and every public
// event and series page.
func Sitemap(origin string, source SitemapSource) fiber.Handler {
	origin = strings.TrimSuffix(origin, "/")
	return func(c fiber.Ctx) error {
		body, err := buildSitemap(c.Context(), origin, source)
		if err != nil {
			return err
		}
		return c.Type("xml", "utf-8").Send(body)
	}
}

func buildSitemap(ctx context.Context, origin string, source SitemapSource) ([]byte, error) {
	events, err := source.PublicEventSlugs(ctx)
	if err != nil {
		return nil, err
	}
	series, err := source.PublicSeriesSlugs(ctx)
	if err != nil {
		return nil, err
	}
	set := urlSet{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, p := range staticPages {
		set.URLs = append(set.URLs, sitemapURL{Loc: origin + p})
	}
	set.URLs = appendSlugURLs(set.URLs, origin+"/e/", events)
	set.URLs = appendSlugURLs(set.URLs, origin+"/s/", series)
	// encoding/xml escapes &, <, > and quotes in every <loc>.
	out, err := xml.Marshal(set)
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), out...), nil
}

func appendSlugURLs(urls []sitemapURL, prefix string, slugs []string) []sitemapURL {
	for _, slug := range slugs {
		urls = append(urls, sitemapURL{Loc: prefix + url.PathEscape(slug)})
	}
	return urls
}
