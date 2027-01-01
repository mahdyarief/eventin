package ticketpdf

import (
	"fmt"
	"strings"
	"unicode"

	"eventin/internal/lib/eventdate"
)

// RGB holds normalized 0..1 PDF color components.
type RGB struct {
	R, G, B float64
}

var defaultAccent = RGB{R: 0.059, G: 0.463, B: 0.431} // #0f766e

// ParseHexColor parses "#rrggbb" or "rrggbb" into normalized RGB, falling back to defaultAccent.
func ParseHexColor(hex string) RGB {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 {
		return defaultAccent
	}
	var r, g, b uint8
	if _, err := fmt.Sscanf(s, "%02x%02x%02x", &r, &g, &b); err != nil {
		return defaultAccent
	}
	return RGB{
		R: float64(r) / 255.0,
		G: float64(g) / 255.0,
		B: float64(b) / 255.0,
	}
}

// sanitizeText folds common Unicode punctuation to ASCII so built-in Type1
// PDF fonts render Indonesian text cleanly without missing glyphs.
func sanitizeText(input string) string {
	var b strings.Builder
	b.Grow(len(input))
	for _, r := range input {
		switch r {
		case '\u2013', '\u2014', '\u2212':
			b.WriteByte('-')
		case '\u2018', '\u2019', '\u02bc':
			b.WriteByte('\'')
		case '\u201c', '\u201d':
			b.WriteByte('"')
		case '\u2022', '\u00b7':
			b.WriteString(" - ")
		case '\u2026':
			b.WriteString("...")
		case '\u00a0':
			b.WriteByte(' ')
		default:
			if r >= 0x20 && r <= 0x7e {
				b.WriteRune(r)
				continue
			}
			if r >= 0xa1 && r <= 0xff && !unicode.IsControl(r) {
				b.WriteByte(byte(r))
				continue
			}
			if unicode.IsSpace(r) {
				b.WriteByte(' ')
			}
		}
	}
	return strings.TrimSpace(strings.Join(strings.Fields(b.String()), " "))
}

// escapePDF escapes special PDF literal string delimiters.
func escapePDF(input string) string {
	safe := sanitizeText(input)
	r := strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`)
	return r.Replace(safe)
}

// wrapText splits a string into lines roughly within maxChars per line.
func wrapText(input string, maxChars int) []string {
	clean := sanitizeText(input)
	if clean == "" {
		return nil
	}
	if maxChars <= 0 {
		return []string{clean}
	}
	words := strings.Fields(clean)
	var lines []string
	current := ""
	for _, word := range words {
		if current == "" {
			current = word
			continue
		}
		if len(current)+1+len(word) <= maxChars {
			current += " " + word
			continue
		}
		lines = append(lines, current)
		current = word
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

// formatEventTime formats the event schedule followed by its IANA timezone name.
func formatEventTime(t TicketData) string {
	label := eventdate.Format(t.StartsAt, t.Timezone, t.HijriDate, t.EndTimeLabel)
	if label == "" {
		return ""
	}
	return fmt.Sprintf("%s (%s)", label, firstNonEmpty(t.Timezone, "UTC"))
}

// FormatArea returns a human-readable label for ikhwan/akhwat areas.
func FormatArea(area string) string {
	switch strings.ToLower(strings.TrimSpace(area)) {
	case "ikhwan":
		return "Ikhwan"
	case "akhwat":
		return "Akhwat"
	default:
		return ""
	}
}

// SafeFilename converts an arbitrary string into a filesystem-safe slug segment.
func SafeFilename(input, fallback string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(input)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 48 {
		out = strings.Trim(out[:48], "-")
	}
	if out == "" {
		return fallback
	}
	return out
}
