package emailtpl

import (
	"bytes"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	xhtml "golang.org/x/net/html"
)

const (
	MaxSubjectRunes = 200
	MaxBodyRunes    = 20000

	DefaultSubject  = "Tiket Anda — {{event}}"
	DefaultBodyHTML = `<p>Assalamu’alaikum <strong>{{name}}</strong>,</p>
<p>Pendaftaran Anda untuk acara <strong>{{event}}</strong> telah dikonfirmasi.</p>
<ul>
  <li><strong>Waktu:</strong> {{time}}</li>
  <li><strong>Lokasi:</strong> {{location}}</li>
  <li><strong>HTM:</strong> {{price}}</li>
  <li><strong>Sesi:</strong> {{session}}</li>
  <li><strong>Area:</strong> {{area}}</li>
  <li><strong>Gerbang:</strong> {{gate}}</li>
  <li><strong>Kode Tiket:</strong> <code>{{code}}</code></li>
</ul>
<p>Tunjukkan QR code terlampir atau kode tiket di atas kepada petugas saat check-in.</p>
<p>Anda juga dapat membuka tiket pribadi melalui tautan berikut: <a href="{{ticket_url}}">Lihat Tiket QR</a>.</p>
<p>Simpan tiket ini untuk Anda sendiri. Jazakallahu khairan.</p>`
)

// Placeholder describes a safe template variable available to organizers.
type Placeholder struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Example     string `json:"example"`
}

// SupportedPlaceholders is the single source of truth for allowed variables.
var SupportedPlaceholders = []Placeholder{
	{Key: "name", Label: "Nama", Description: "Nama peserta", Example: "Ahmad Fauzi"},
	{Key: "event", Label: "Acara", Description: "Judul acara", Example: "Kajian Fiqih Muamalah"},
	{Key: "time", Label: "Waktu", Description: "Tanggal & jam acara", Example: "Ahad, 27 Desember 2026 / 18 Rajab 1448 H · 09.00 WIB"},
	{Key: "location", Label: "Lokasi", Description: "Tempat pelaksanaan", Example: "Masjid Al-Ikhlas, Aula Utama"},
	{Key: "price", Label: "HTM", Description: "Harga tiket masuk acara", Example: "Rp50.000"},
	{Key: "session", Label: "Sesi", Description: "Nama sesi (bila ada)", Example: "Sesi Pagi"},
	{Key: "area", Label: "Area", Description: "Area ikhwan/akhwat (bila ada)", Example: "Ikhwan"},
	{Key: "gate", Label: "Gerbang", Description: "Gerbang masuk (bila ada)", Example: "Gerbang A (Ikhwan)"},
	{Key: "code", Label: "Kode Tiket", Description: "Kode tiket manual", Example: "EVTN-4K9M-2P7Q"},
	{Key: "ticket_url", Label: "URL Tiket", Description: "Tautan tiket pribadi", Example: "https://eventin.id/e/kajian-fiqih#ticket=contoh"},
	{Key: "organizer", Label: "Penyelenggara", Description: "Nama penyelenggara", Example: "Masjid Al-Ikhlas"},
	{Key: "organizer_contact", Label: "Kontak Penyelenggara", Description: "Kontak publik penyelenggara", Example: "sekretariat@alikhlas.id"},
}

// TemplateData holds values substituted into an email template.
type TemplateData struct {
	Name             string
	Event            string
	Time             string
	Location         string
	Price            string
	Session          string
	Area             string
	Gate             string
	Code             string
	TicketURL        string
	OrganizerAppName string
	OrganizerName    string
	OrganizerContact string
}

// RenderedEmail is the finalized subject, HTML body, and plain-text fallback.
type RenderedEmail struct {
	Subject string
	HTML    string
	Text    string
}

var (
	allowedEmailTags = map[string]bool{
		"p": true, "br": true, "hr": true,
		"h1": true, "h2": true, "h3": true,
		"ul": true, "ol": true, "li": true,
		"blockquote": true, "strong": true, "b": true,
		"em": true, "i": true, "u": true, "s": true,
		"code": true, "a": true,
	}
	voidEmailTags = map[string]bool{"br": true, "hr": true}
	droppedTags   = map[string]bool{
		"script": true, "style": true, "iframe": true,
		"object": true, "embed": true, "svg": true,
		"math": true, "noscript": true, "template": true,
		"form": true, "input": true, "button": true, "meta": true, "link": true,
	}
	placeholderPattern = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_]+)\s*\}\}`)
	anyBracePattern    = regexp.MustCompile(`\{\{([^}]*)\}\}`)
	stripTagsPattern   = regexp.MustCompile(`<[^>]*>`)
	multiBlankLines    = regexp.MustCompile(`\n{3,}`)
)

func allowedKeys() map[string]bool {
	m := make(map[string]bool, len(SupportedPlaceholders))
	for _, p := range SupportedPlaceholders {
		m[p.Key] = true
	}
	return m
}

// SampleData builds realistic preview data from SupportedPlaceholders.
func SampleData(organizerAppName, organizerName, organizerContact string) TemplateData {
	if strings.TrimSpace(organizerAppName) == "" {
		organizerAppName = "Eventin"
	}
	if strings.TrimSpace(organizerName) == "" {
		organizerName = "Masjid Al-Ikhlas"
	}
	if strings.TrimSpace(organizerContact) == "" {
		organizerContact = "sekretariat@alikhlas.id"
	}
	return TemplateData{
		Name:             "Ahmad Fauzi",
		Event:            "Kajian Fiqih Muamalah",
		Time:             "Ahad, 27 Desember 2026 / 18 Rajab 1448 H · 09.00 WIB",
		Location:         "Masjid Al-Ikhlas, Aula Utama",
		Price:            "Rp50.000",
		Session:          "Sesi Pagi",
		Area:             "Ikhwan",
		Gate:             "Gerbang A (Ikhwan)",
		Code:             "EVTN-4K9M-2P7Q",
		TicketURL:        "https://eventin.id/e/kajian-fiqih#ticket=contoh",
		OrganizerAppName: organizerAppName,
		OrganizerName:    organizerName,
		OrganizerContact: organizerContact,
	}
}

func safeURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.HasPrefix(trimmed, "//") {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return ""
	}
	switch strings.ToLower(u.Scheme) {
	case "https", "http", "mailto":
		return u.String()
	default:
		return ""
	}
}

func safeAttrHref(attrs []xhtml.Attribute) string {
	for _, attr := range attrs {
		if !strings.EqualFold(attr.Key, "href") {
			continue
		}
		raw := strings.TrimSpace(attr.Val)
		// Preserve exact placeholder href so RenderDocument can substitute safely.
		if strings.HasPrefix(raw, "{{") && strings.HasSuffix(raw, "}}") {
			token := strings.TrimSpace(raw[2 : len(raw)-2])
			if token == "ticket_url" {
				return "{{ticket_url}}"
			}
			return ""
		}
		return safeURL(raw)
	}
	return ""
}

// SanitizeHTML strips disallowed tags, attributes, event handlers, and unsafe
// URL schemes using an allowlist HTML tokenizer.
func SanitizeHTML(input string) string {
	if strings.TrimSpace(input) == "" {
		return ""
	}
	z := xhtml.NewTokenizer(strings.NewReader(input))
	var buf bytes.Buffer
	var open []string
	var skipStack []string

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
			if droppedTags[tag] {
				if tt == xhtml.StartTagToken {
					skipStack = append(skipStack, tag)
				}
				continue
			}
			if len(skipStack) > 0 || !allowedEmailTags[tag] {
				continue
			}
			writeEmailTag(&buf, tag, tok.Attr)
			if !voidEmailTags[tag] && tt == xhtml.StartTagToken {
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
			if !allowedEmailTags[tag] || voidEmailTags[tag] {
				continue
			}
			closeEmailTag(&buf, &open, tag)
		}
	}
	for i := len(open) - 1; i >= 0; i-- {
		buf.WriteString("</" + open[i] + ">")
	}
	return strings.TrimSpace(buf.String())
}

func writeEmailTag(buf *bytes.Buffer, tag string, attrs []xhtml.Attribute) {
	if tag != "a" {
		buf.WriteString("<" + tag + ">")
		return
	}
	href := safeAttrHref(attrs)
	if href == "" {
		buf.WriteString("<a>")
		return
	}
	buf.WriteString(`<a href="` + html.EscapeString(href) + `" target="_blank" rel="noopener noreferrer" style="color:#0f766e;text-decoration:underline;">`)
}

func closeEmailTag(buf *bytes.Buffer, open *[]string, tag string) {
	for i := len(*open) - 1; i >= 0; i-- {
		if (*open)[i] != tag {
			continue
		}
		for j := len(*open) - 1; j >= i; j-- {
			buf.WriteString("</" + (*open)[j] + ">")
		}
		*open = (*open)[:i]
		return
	}
}

func validatePlaceholders(input string, allowed map[string]bool) error {
	for _, match := range anyBracePattern.FindAllStringSubmatch(input, -1) {
		token := strings.TrimSpace(match[1])
		if !allowed[token] {
			return fmt.Errorf("placeholder {{%s}} tidak dikenali", token)
		}
	}
	return nil
}

// ValidateTemplate validates subject and HTML body, strips unsafe markup,
// rejects unknown placeholders, and prevents header injection in subjects.
func ValidateTemplate(subject, bodyHTML string) (string, string, error) {
	cleanSubject := strings.TrimSpace(strings.NewReplacer("\r", " ", "\n", " ").Replace(subject))
	if cleanSubject == "" {
		return "", "", fmt.Errorf("subjek email tidak boleh kosong")
	}
	if strings.ContainsRune(cleanSubject, 0) {
		return "", "", fmt.Errorf("subjek email mengandung karakter tidak valid")
	}
	if utf8.RuneCountInString(cleanSubject) > MaxSubjectRunes {
		return "", "", fmt.Errorf("subjek email maksimal %d karakter", MaxSubjectRunes)
	}
	if strings.ContainsRune(bodyHTML, 0) {
		return "", "", fmt.Errorf("isi email mengandung karakter tidak valid")
	}
	if utf8.RuneCountInString(strings.TrimSpace(bodyHTML)) > MaxBodyRunes {
		return "", "", fmt.Errorf("isi email maksimal %d karakter", MaxBodyRunes)
	}
	allowed := allowedKeys()
	if err := validatePlaceholders(cleanSubject, allowed); err != nil {
		return "", "", err
	}
	if err := validatePlaceholders(bodyHTML, allowed); err != nil {
		return "", "", err
	}
	cleanBody := SanitizeHTML(bodyHTML)
	if strings.TrimSpace(stripTagsPattern.ReplaceAllString(cleanBody, "")) == "" && !strings.Contains(cleanBody, "<a ") {
		return "", "", fmt.Errorf("isi email tidak boleh kosong setelah sanitasi HTML")
	}
	return cleanSubject, cleanBody, nil
}

func valueMap(data TemplateData) map[string]string {
	orgName := strings.TrimSpace(data.OrganizerName)
	if orgName == "" {
		orgName = strings.TrimSpace(data.OrganizerAppName)
	}
	if orgName == "" {
		orgName = "Eventin"
	}
	return map[string]string{
		"name":              strings.TrimSpace(data.Name),
		"event":             strings.TrimSpace(data.Event),
		"time":              strings.TrimSpace(data.Time),
		"location":          strings.TrimSpace(data.Location),
		"price":             strings.TrimSpace(data.Price),
		"session":           strings.TrimSpace(data.Session),
		"area":              strings.TrimSpace(data.Area),
		"gate":              strings.TrimSpace(data.Gate),
		"code":              strings.TrimSpace(data.Code),
		"ticket_url":        safeURL(data.TicketURL),
		"organizer":         orgName,
		"organizer_contact": strings.TrimSpace(data.OrganizerContact),
	}
}

func substitute(input string, values map[string]string, escapeHTML bool) string {
	return placeholderPattern.ReplaceAllStringFunc(input, func(token string) string {
		sub := placeholderPattern.FindStringSubmatch(token)
		if len(sub) < 2 {
			return ""
		}
		val := values[sub[1]]
		if escapeHTML {
			return html.EscapeString(val)
		}
		return val
	})
}

// RenderSubject renders a plain-text single-line subject safe from header injection.
func RenderSubject(subjectTmpl string, data TemplateData) string {
	rendered := substitute(subjectTmpl, valueMap(data), false)
	single := strings.NewReplacer("\r", " ", "\n", " ").Replace(rendered)
	single = strings.TrimSpace(single)
	if single == "" {
		return "Informasi Tiket"
	}
	return single
}

// RenderDocument safely sanitizes the template body, escapes every substituted
// placeholder in a single pass, and wraps the body in organizer-branded HTML.
func RenderDocument(subjectTmpl, bodyTmpl string, data TemplateData) RenderedEmail {
	values := valueMap(data)
	subject := RenderSubject(subjectTmpl, data)
	sanitized := SanitizeHTML(bodyTmpl)
	bodyHTML := substitute(sanitized, values, true)
	wrapped := WrapBrandedHTML(subject, bodyHTML, data)
	plain := htmlToText(bodyHTML, data)
	return RenderedEmail{Subject: subject, HTML: wrapped, Text: plain}
}

// WrapBrandedHTML wraps already-sanitized HTML body content inside a clean
// organizer-branded email layout safe for email clients and sandboxed preview.
func WrapBrandedHTML(title, safeBodyHTML string, data TemplateData) string {
	appName := strings.TrimSpace(data.OrganizerAppName)
	if appName == "" {
		appName = "Eventin"
	}
	orgName := strings.TrimSpace(data.OrganizerName)
	if orgName == "" {
		orgName = appName
	}
	contact := strings.TrimSpace(data.OrganizerContact)
	ticketURL := safeURL(data.TicketURL)

	cta := ""
	if ticketURL != "" {
		cta = fmt.Sprintf(
			`<div style="margin:24px 0 8px;"><a href="%s" target="_blank" rel="noopener noreferrer" style="display:inline-block;background:#0f766e;color:#ffffff;text-decoration:none;font-weight:600;font-size:14px;padding:12px 20px;border-radius:8px;">Buka Tiket Pribadi</a></div>`,
			html.EscapeString(ticketURL),
		)
	}
	footerContact := ""
	if contact != "" {
		footerContact = fmt.Sprintf(`<div style="margin-top:4px;">%s</div>`, html.EscapeString(contact))
	}

	return fmt.Sprintf(`<!doctype html>
<html lang="id">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width,initial-scale=1" />
  <title>%s</title>
</head>
<body style="margin:0;padding:24px 12px;background:#f4f4f5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#18181b;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:600px;margin:0 auto;background:#ffffff;border:1px solid #e4e4e7;border-radius:12px;overflow:hidden;">
    <tr>
      <td style="background:#134e4a;padding:20px 24px;color:#ffffff;">
        <div style="font-size:12px;letter-spacing:0.06em;text-transform:uppercase;opacity:0.85;">%s</div>
        <div style="font-size:18px;font-weight:700;margin-top:4px;">%s</div>
      </td>
    </tr>
    <tr>
      <td style="padding:24px;font-size:15px;line-height:1.6;color:#27272a;">
        %s
        %s
      </td>
    </tr>
    <tr>
      <td style="padding:16px 24px;background:#fafafa;border-top:1px solid #e4e4e7;font-size:12px;color:#71717a;">
        <div>Email ini dikirim oleh <strong>%s</strong>.</div>
        %s
      </td>
    </tr>
  </table>
</body>
</html>`,
		html.EscapeString(title),
		html.EscapeString(appName),
		html.EscapeString(orgName),
		safeBodyHTML,
		cta,
		html.EscapeString(orgName),
		footerContact,
	)
}

func htmlToText(bodyHTML string, data TemplateData) string {
	r := strings.NewReplacer(
		"<br>", "\n", "<br/>", "\n", "<br />", "\n",
		"</p>", "\n\n", "</li>", "\n", "<li>", "- ",
		"</h1>", "\n\n", "</h2>", "\n\n", "</h3>", "\n\n",
		"<hr>", "\n---\n", "<hr/>", "\n---\n",
	)
	stripped := stripTagsPattern.ReplaceAllString(r.Replace(bodyHTML), "")
	text := strings.TrimSpace(html.UnescapeString(stripped))
	text = multiBlankLines.ReplaceAllString(text, "\n\n")
	if url := safeURL(data.TicketURL); url != "" && !strings.Contains(text, url) {
		text += "\n\nTautan tiket:\n" + url
	}
	return strings.TrimSpace(text)
}
