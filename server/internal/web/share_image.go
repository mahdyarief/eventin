package web

import (
	"strings"

	"eventin/internal/lib/siteimage"
)

// heroHiddenContent is the site-hero tag of a site without a picture; any other
// value is the URL of the uploaded one (see site-head.ts).
const heroHiddenContent = "none"

func heroContent(site Site) string {
	if site.HeroHidden {
		return heroHiddenContent
	}
	return siteimage.URL(site.HeroFile)
}

// sharedImage is the picture of a link preview; the zero value means none.
type sharedImage struct {
	url   string // absolute
	large bool   // wide enough for the large card
}

// shareImage picks the picture of pages without their own: the hero, else the
// logo, else the bundled illustration unless the site turned pictures off.
func (r metaResolver) shareImage(site Site) sharedImage {
	hero := siteimage.URL(site.HeroFile)
	if hero != "" && !site.HeroHidden {
		return sharedImage{url: r.origin + hero, large: true}
	}
	if siteimage.URL(site.LogoFile) != "" {
		return sharedImage{url: r.origin + siteimage.URLPrefix + siteimage.IconFile(site.LogoFile, siteimage.IconLarge)}
	}
	if site.HeroHidden {
		return sharedImage{}
	}
	return sharedImage{url: r.origin + fallbackImage, large: true}
}

func writeSharedImage(b *strings.Builder, m pageMeta) {
	card := "summary"
	if m.image.large {
		card = "summary_large_image"
	}
	if m.image.url != "" {
		writeMeta(b, "property", "og:image", m.image.url)
		writeMeta(b, "property", "og:image:alt", m.title)
	}
	writeMeta(b, "name", "twitter:card", card)
}
