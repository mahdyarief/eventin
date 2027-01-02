package web

import (
	"bytes"
	"html"
	"regexp"
	"strings"
)

// pageMeta is the server-rendered <head> of one SPA response, so link previews
// and crawlers get real content without running JavaScript.
type pageMeta struct {
	siteName    string
	title       string
	description string
	url         string // absolute canonical URL; empty for pages that must not be promoted
	image       string // absolute image URL
	ogType      string
	style       string // validated storefront CSS rule; empty when using defaults
	brand       string // logo and icon tags; empty when neither is uploaded
	noIndex     bool
	status      int
}

var (
	htmlLangAttr = regexp.MustCompile(`<html\s+lang="[^"]*"`)
	titleElement = regexp.MustCompile(`(?s)<title>.*?</title>`)
)

// renderHead returns index with lang="id" and its <title> replaced by the
// escaped metadata block. Every value is escaped: titles and places are
// organizer input.
func renderHead(index []byte, m pageMeta) []byte {
	out := htmlLangAttr.ReplaceAll(index, []byte(`<html lang="id"`))
	block := []byte(headTags(m))
	if loc := titleElement.FindIndex(out); loc != nil {
		return append(append(append([]byte{}, out[:loc[0]]...), block...), out[loc[1]:]...)
	}
	return bytes.Replace(out, []byte("</head>"), append(block, []byte("</head>")...), 1)
}

func headTags(m pageMeta) string {
	name := m.siteName
	if name == "" {
		name = siteName
	}
	var b strings.Builder
	b.WriteString("<title>" + html.EscapeString(m.title) + "</title>")
	writeMeta(&b, "name", "description", m.description)
	if m.noIndex {
		writeMeta(&b, "name", "robots", "noindex, nofollow")
	}
	if m.url != "" {
		b.WriteString(`<link rel="canonical" href="` + html.EscapeString(m.url) + `">`)
	}
	writeMeta(&b, "property", "og:site_name", name)
	writeMeta(&b, "property", "og:locale", "id_ID")
	writeMeta(&b, "property", "og:title", m.title)
	writeMeta(&b, "property", "og:type", m.ogType)
	writeMeta(&b, "property", "og:description", m.description)
	if m.url != "" {
		writeMeta(&b, "property", "og:url", m.url)
	}
	writeMeta(&b, "property", "og:image", m.image)
	writeMeta(&b, "property", "og:image:alt", m.title)
	writeMeta(&b, "name", "twitter:card", "summary_large_image")
	b.WriteString(m.brand)
	if m.style != "" {
		b.WriteString("<style>" + m.style + "</style>")
	}
	return b.String()
}

func writeMeta(b *strings.Builder, attr, key, content string) {
	b.WriteString(`<meta ` + attr + `="` + key + `" content="` + html.EscapeString(content) + `">`)
}
