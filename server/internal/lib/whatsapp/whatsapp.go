package whatsapp

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxTemplateRunes = 2000

// DefaultTemplate is the built-in Indonesian WhatsApp message template used
// when neither the event nor the global default has a custom override.
const DefaultTemplate = `Assalamu'alaikum {{name}},

Berikut informasi tiket Anda untuk acara *{{event}}*:
- Waktu: {{time}}
- Lokasi: {{location}}
- HTM: {{price}}
- Sesi: {{session}}
- Gerbang: {{gate}}
- Kode Tiket: {{code}}

Lihat tiket QR Anda di sini:
{{ticket_url}}

Jazakallahu khairan.`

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
	{Key: "gate", Label: "Gerbang", Description: "Gerbang masuk (bila ada)", Example: "Gerbang A (Ikhwan)"},
	{Key: "code", Label: "Kode Tiket", Description: "Kode tiket manual", Example: "EVTN-4K9M-2P7Q"},
	{Key: "ticket_url", Label: "URL Tiket", Description: "Tautan tiket / halaman acara", Example: "https://eventin.id/e/kajian-fiqih#ticket=abc"},
}

// TemplateData holds the concrete values substituted into a WhatsApp template.
type TemplateData struct {
	Name      string
	Event     string
	Time      string
	Location  string
	Price     string
	Session   string
	Gate      string
	Code      string
	TicketURL string
}

var (
	placeholderPattern = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_]+)\s*\}\}`)
	anyBracePattern    = regexp.MustCompile(`\{\{([^}]*)\}\}`)
	multiBlankLines    = regexp.MustCompile(`\n{3,}`)
)

func allowedKeyMap() map[string]bool {
	allowed := make(map[string]bool, len(SupportedPlaceholders))
	for _, p := range SupportedPlaceholders {
		allowed[p.Key] = true
	}
	return allowed
}

// ValidateTemplate trims and checks a template body for length, control bytes,
// and unknown placeholders.
func ValidateTemplate(raw string) (string, error) {
	body := strings.TrimSpace(raw)
	if body == "" {
		return "", fmt.Errorf("templat pesan WhatsApp tidak boleh kosong")
	}
	if strings.ContainsRune(body, 0) {
		return "", fmt.Errorf("templat pesan WhatsApp mengandung karakter tidak valid")
	}
	if utf8.RuneCountInString(body) > MaxTemplateRunes {
		return "", fmt.Errorf("templat pesan WhatsApp maksimal %d karakter", MaxTemplateRunes)
	}
	allowed := allowedKeyMap()
	for _, match := range anyBracePattern.FindAllStringSubmatch(body, -1) {
		token := strings.TrimSpace(match[1])
		if !allowed[token] {
			return "", fmt.Errorf("placeholder {{%s}} tidak dikenali", token)
		}
	}
	return body, nil
}

// NormalizePhone converts Indonesian local numbers (e.g. 0812...) into
// international WhatsApp format (62812...). Returns "" if no digits remain.
func NormalizePhone(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	digits := b.String()
	if digits == "" {
		return ""
	}
	switch {
	case strings.HasPrefix(digits, "0062"):
		digits = "62" + digits[4:]
	case strings.HasPrefix(digits, "620"):
		digits = "62" + digits[3:]
	case strings.HasPrefix(digits, "0"):
		digits = "62" + digits[1:]
	case strings.HasPrefix(digits, "8") && len(digits) >= 9:
		digits = "62" + digits
	}
	return digits
}

// RenderTemplate substitutes supported placeholders in a single pass so
// attacker-controlled values containing {{...}} are never re-expanded.
func RenderTemplate(tmpl string, data TemplateData) string {
	values := map[string]string{
		"name":       strings.TrimSpace(data.Name),
		"event":      strings.TrimSpace(data.Event),
		"time":       strings.TrimSpace(data.Time),
		"location":   strings.TrimSpace(data.Location),
		"price":      strings.TrimSpace(data.Price),
		"session":    strings.TrimSpace(data.Session),
		"gate":       strings.TrimSpace(data.Gate),
		"code":       strings.TrimSpace(data.Code),
		"ticket_url": strings.TrimSpace(data.TicketURL),
	}
	rendered := placeholderPattern.ReplaceAllStringFunc(tmpl, func(token string) string {
		sub := placeholderPattern.FindStringSubmatch(token)
		if len(sub) < 2 {
			return ""
		}
		return values[sub[1]]
	})
	return strings.TrimSpace(multiBlankLines.ReplaceAllString(rendered, "\n\n"))
}

// BuildShareURL returns a https://wa.me/<phone>?text=... URL with URL-encoded
// message text. When phone is empty, wa.me/?text=... lets the user pick a chat.
func BuildShareURL(phone, message string) string {
	normalized := NormalizePhone(phone)
	encoded := url.QueryEscape(message)
	if normalized == "" {
		return "https://wa.me/?text=" + encoded
	}
	return "https://wa.me/" + normalized + "?text=" + encoded
}
