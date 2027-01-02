package storefront

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const maxDocumentEnvelopeBytes = MaxConfigBytes + (4 << 10)

// Export wraps c into a portable Document envelope.
func Export(c Config, appVersion string, now time.Time) Document {
	theme := make(map[string]string, len(c.Theme))
	for k, v := range c.Theme {
		theme[k] = strings.ToLower(v)
	}
	return Document{
		Format:        DocumentFormat,
		SchemaVersion: SchemaVersion,
		AppVersion:    appVersion,
		ExportedAt:    now.UTC(),
		Config: Config{
			SchemaVersion: SchemaVersion,
			Theme:         theme,
			SEO:           c.SEO,
		},
	}
}

// Import strictly validates an exported Document envelope and its Config.
func Import(raw []byte) (Config, error) {
	if len(raw) > maxDocumentEnvelopeBytes {
		return Config{}, newValidationError([]Issue{{
			Path:    "",
			Code:    CodeTooLong,
			Message: fmt.Sprintf("Ukuran dokumen melebihi batas %d byte.", maxDocumentEnvelopeBytes),
		}})
	}

	fields, issues := decodeStrictObject(raw, "")
	if fields == nil {
		return Config{}, newValidationError(issues)
	}
	for _, k := range sortedKeys(fields) {
		switch k {
		case "format", "schema_version", "app_version", "exported_at", "config":
		default:
			issues = append(issues, unknownFieldIssue(k))
		}
	}

	var format string
	if rawFmt, ok := fields["format"]; !ok || json.Unmarshal(rawFmt, &format) != nil || format != DocumentFormat {
		issues = append(issues, Issue{
			Path:    "format",
			Code:    CodeUnsupportedFormat,
			Message: fmt.Sprintf("Format dokumen harus %q.", DocumentFormat),
		})
	}

	if _, verIssue := upgrade(fields); verIssue != nil {
		issues = append(issues, *verIssue)
	}

	rawConfig, hasConfig := fields["config"]
	if !hasConfig {
		issues = append(issues, Issue{
			Path:    "config",
			Code:    CodeInvalidType,
			Message: "config wajib berupa objek konfigurasi storefront.",
		})
	}
	if len(issues) > 0 {
		return Config{}, newValidationError(issues)
	}
	return Parse(rawConfig)
}
