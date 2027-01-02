// Package storefront validates, resolves, renders, and exports public theme
// and SEO configuration. Token definitions live in tokens.json.
package storefront

import (
	"fmt"
	"strings"
	"time"
)

const (
	SchemaVersion  = 1
	MaxConfigBytes = 16 << 10

	DocumentFormat = "eventin.storefront"

	maxSEOTitleRunes       = 70
	maxSEODescriptionRunes = 200
)

// Config is the versioned storefront customization document.
type Config struct {
	SchemaVersion int               `json:"schema_version"`
	Theme         map[string]string `json:"theme"`
	SEO           SEO               `json:"seo"`
}

// SEO holds optional public metadata overrides.
type SEO struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

// Patch updates selected storefront fields; nil values restore defaults and
// omitted keys keep their existing value.
type Patch struct {
	Theme map[string]*string `json:"theme"`
	SEO   map[string]*string `json:"seo"`
}

// Issue describes one validation failure for a storefront config or document.
type Issue struct {
	Path     string   `json:"path"`
	Code     string   `json:"code"`
	Against  string   `json:"against,omitempty"`
	Measured *float64 `json:"measured,omitempty"`
	Required *float64 `json:"required,omitempty"`
	Message  string   `json:"message"`
}

// ValidationError collects every issue found while checking a storefront config.
type ValidationError struct {
	Message string
	Issues  []Issue
}

func (e *ValidationError) Error() string {
	return e.Message
}

// Contrast records a measured WCAG contrast ratio for display.
type Contrast struct {
	Foreground string  `json:"foreground"`
	Background string  `json:"background"`
	Ratio      float64 `json:"ratio"`
	Required   float64 `json:"required"`
}

// Document wraps a Config for portable export and import.
type Document struct {
	Format        string    `json:"format"`
	SchemaVersion int       `json:"schema_version"`
	AppVersion    string    `json:"app_version"`
	ExportedAt    time.Time `json:"exported_at"`
	Config        Config    `json:"config"`
}

// Default returns an empty v1 configuration that falls back to built-in tokens.
func Default() Config {
	return Config{
		SchemaVersion: SchemaVersion,
		Theme:         map[string]string{},
		SEO:           SEO{},
	}
}

// Resolve returns every storefront token (editable and derived) with defaults
// filled in for any unset keys.
func Resolve(c Config) map[string]string {
	out := make(map[string]string, len(spec.CSSOrder))
	for _, tok := range spec.Tokens {
		val := tok.Default
		if override, ok := c.Theme[tok.Name]; ok && override != "" {
			val = strings.ToLower(override)
		}
		out[tok.Name] = val
	}
	for _, d := range spec.Derived {
		if d.Value != "" {
			out[d.Name] = strings.ToLower(d.Value)
			continue
		}
		out[d.Name] = out[d.From]
	}
	return out
}

// CSS returns a single style rule for .light-scope containing every resolved
// token in stable order, or "" when no theme token is customized. The web login
// page detects a live theme by this selector (web/src/lib/storefront-theme.ts).
func CSS(c Config) string {
	if len(c.Theme) == 0 {
		return ""
	}
	resolved := Resolve(c)
	var b strings.Builder
	b.WriteString("html .light-scope{")
	for _, name := range spec.CSSOrder {
		cssName := strings.ReplaceAll(name, "_", "-")
		fmt.Fprintf(&b, "--%s:%s;", cssName, resolved[name])
	}
	b.WriteByte('}')
	return b.String()
}
