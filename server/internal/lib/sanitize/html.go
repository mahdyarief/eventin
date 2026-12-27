package sanitize

import (
	"bytes"
	"html"
	"net/url"
	"strings"

	xhtml "golang.org/x/net/html"
)

var allowedTags = map[string]bool{
	"p":          true,
	"br":         true,
	"h2":         true,
	"h3":         true,
	"ul":         true,
	"ol":         true,
	"li":         true,
	"blockquote": true,
	"strong":     true,
	"b":          true,
	"em":         true,
	"i":          true,
	"u":          true,
	"s":          true,
	"code":       true,
	"a":          true,
}

var voidTags = map[string]bool{
	"br": true,
}

var droppedSubtrees = map[string]bool{
	"script":   true,
	"style":    true,
	"iframe":   true,
	"object":   true,
	"embed":    true,
	"svg":      true,
	"math":     true,
	"noscript": true,
	"template": true,
}

var emptyTagReplacer = strings.NewReplacer(
	"<p>", "", "</p>", "",
	"<br>", "", "<br/>", "",
	"<h2>", "", "</h2>", "",
	"<h3>", "", "</h3>", "",
	"<ul>", "", "</ul>", "",
	"<ol>", "", "</ol>", "",
	"<li>", "", "</li>", "",
	"<blockquote>", "", "</blockquote>", "",
	"<strong>", "", "</strong>", "",
	"<b>", "", "</b>", "",
	"<em>", "", "</em>", "",
	"<i>", "", "</i>", "",
	"<u>", "", "</u>", "",
	"<s>", "", "</s>", "",
	"<code>", "", "</code>", "",
	"&nbsp;", " ",
)

func safeHref(attrs []xhtml.Attribute) string {
	for _, attr := range attrs {
		if !strings.EqualFold(attr.Key, "href") {
			continue
		}
		raw := strings.TrimSpace(attr.Val)
		if raw == "" || strings.HasPrefix(raw, "//") {
			return ""
		}
		u, err := url.Parse(raw)
		if err != nil {
			return ""
		}
		scheme := strings.ToLower(u.Scheme)
		if scheme == "https" || scheme == "http" || scheme == "mailto" {
			return u.String()
		}
		return ""
	}
	return ""
}

func writeStartTag(buf *bytes.Buffer, tag string, attrs []xhtml.Attribute) {
	if tag != "a" {
		buf.WriteString("<" + tag + ">")
		return
	}
	href := safeHref(attrs)
	if href == "" {
		buf.WriteString("<a>")
		return
	}
	buf.WriteString(`<a href="` + html.EscapeString(href) + `" target="_blank" rel="noopener noreferrer">`)
}

// HTML strips disallowed tags, attributes, and dangerous URLs from rich text
// using an allowlist tokenizer, returning "" when only empty markup remains.
func HTML(input string) string {
	if strings.TrimSpace(input) == "" {
		return ""
	}
	z := xhtml.NewTokenizer(strings.NewReader(input))
	var buf bytes.Buffer
	var open []string
	skipStack := []string{}

	for {
		tt := z.Next()
		if tt == xhtml.ErrorToken {
			break
		}
		switch tt {
		case xhtml.TextToken:
			if len(skipStack) > 0 {
				continue
			}
			buf.WriteString(html.EscapeString(string(z.Text())))
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			tok := z.Token()
			tag := strings.ToLower(tok.Data)
			if droppedSubtrees[tag] {
				if tt == xhtml.StartTagToken {
					skipStack = append(skipStack, tag)
				}
				continue
			}
			if len(skipStack) > 0 || !allowedTags[tag] {
				continue
			}
			writeStartTag(&buf, tag, tok.Attr)
			if !voidTags[tag] && tt == xhtml.StartTagToken {
				open = append(open, tag)
			}
		case xhtml.EndTagToken:
			tag := strings.ToLower(z.Token().Data)
			if len(skipStack) > 0 {
				if skipStack[len(skipStack)-1] == tag {
					skipStack = skipStack[:len(skipStack)-1]
				}
				continue
			}
			if !allowedTags[tag] || voidTags[tag] {
				continue
			}
			for i := len(open) - 1; i >= 0; i-- {
				if open[i] != tag {
					continue
				}
				for j := len(open) - 1; j >= i; j-- {
					buf.WriteString("</" + open[j] + ">")
				}
				open = open[:i]
				break
			}
		}
	}

	for i := len(open) - 1; i >= 0; i-- {
		buf.WriteString("</" + open[i] + ">")
	}

	out := strings.TrimSpace(buf.String())
	if strings.TrimSpace(emptyTagReplacer.Replace(out)) == "" && !strings.Contains(out, "<a ") {
		return ""
	}
	return out
}
