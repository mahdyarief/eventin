package storefront

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Parse strictly validates a serialized Config for saving, importing, or rollback.
func Parse(raw []byte) (Config, error) {
	return parseConfig(raw, true)
}

// Load validates shape, version, field names, hex format, and SEO constraints
// without contrast or OKLCH rules so already-published themes can still render.
func Load(raw []byte) (Config, error) {
	return parseConfig(raw, false)
}

// Apply applies a Patch onto a copy of base and fully validates the resulting
// Config (including untouched values inherited from base).
func Apply(base Config, p Patch) (Config, error) {
	next := Config{
		SchemaVersion: SchemaVersion,
		Theme:         make(map[string]string, len(base.Theme)),
		SEO:           base.SEO,
	}

	var issues []Issue
	invalid := map[string]bool{}
	issues, invalid = applyThemePatch(base.Theme, next.Theme, p.Theme, issues, invalid)
	issues = applySEOPatch(&next.SEO, p.SEO, issues)
	issues = append(issues, validatePalette(next, invalid)...)
	if len(issues) > 0 {
		return Config{}, newValidationError(issues)
	}
	return next, nil
}

func applyThemePatch(baseTheme, dst map[string]string, patch map[string]*string, issues []Issue, invalid map[string]bool) ([]Issue, map[string]bool) {
	for _, k := range sortedKeys(baseTheme) {
		if _, patched := patch[k]; patched {
			continue
		}
		if !isEditableToken(k) {
			issues = append(issues, unknownFieldIssue("theme."+k))
			continue
		}
		val, issue := validateHexValue("theme."+k, baseTheme[k])
		if issue != nil {
			invalid[k] = true
			issues = append(issues, *issue)
			continue
		}
		dst[k] = val
	}
	for _, k := range sortedKeys(patch) {
		v := patch[k]
		if !isEditableToken(k) {
			if _, inBase := baseTheme[k]; inBase && v == nil {
				delete(dst, k)
				continue
			}
			issues = append(issues, unknownFieldIssue("theme."+k))
			continue
		}
		if v == nil {
			delete(dst, k)
			continue
		}
		val, issue := validateHexValue("theme."+k, *v)
		if issue != nil {
			invalid[k] = true
			issues = append(issues, *issue)
			continue
		}
		dst[k] = val
	}
	return issues, invalid
}

func applySEOPatch(seo *SEO, patch map[string]*string, issues []Issue) []Issue {
	if _, patched := patch["title"]; !patched && seo.Title != "" {
		val, issue := validateSEOField("seo.title", seo.Title, maxSEOTitleRunes)
		if issue != nil {
			issues = append(issues, *issue)
		} else {
			seo.Title = val
		}
	}
	if _, patched := patch["description"]; !patched && seo.Description != "" {
		val, issue := validateSEOField("seo.description", seo.Description, maxSEODescriptionRunes)
		if issue != nil {
			issues = append(issues, *issue)
		} else {
			seo.Description = val
		}
	}
	for _, k := range sortedKeys(patch) {
		v := patch[k]
		switch k {
		case "title":
			if v == nil {
				seo.Title = ""
				continue
			}
			val, issue := validateSEOField("seo.title", *v, maxSEOTitleRunes)
			if issue != nil {
				issues = append(issues, *issue)
				continue
			}
			seo.Title = val
		case "description":
			if v == nil {
				seo.Description = ""
				continue
			}
			val, issue := validateSEOField("seo.description", *v, maxSEODescriptionRunes)
			if issue != nil {
				issues = append(issues, *issue)
				continue
			}
			seo.Description = val
		default:
			issues = append(issues, unknownFieldIssue("seo."+k))
		}
	}
	return issues
}

func parseConfig(raw []byte, strictPalette bool) (Config, error) {
	if len(raw) > MaxConfigBytes {
		return Config{}, newValidationError([]Issue{{
			Path:    "",
			Code:    CodeTooLong,
			Message: fmt.Sprintf("Ukuran konfigurasi melebihi batas %d byte.", MaxConfigBytes),
		}})
	}

	fields, issues := decodeStrictObject(raw, "")
	if fields == nil {
		return Config{}, newValidationError(issues)
	}

	ver, verIssue := upgrade(fields)
	if verIssue != nil {
		return Config{}, newValidationError([]Issue{*verIssue})
	}

	cfg := Default()
	cfg.SchemaVersion = ver
	invalid := map[string]bool{}

	for _, k := range sortedKeys(fields) {
		if k != "schema_version" && k != "theme" && k != "seo" {
			issues = append(issues, unknownFieldIssue(k))
		}
	}

	themeIssues, themeInvalid := parseThemeField(fields, cfg.Theme)
	issues = append(issues, themeIssues...)
	for k := range themeInvalid {
		invalid[k] = true
	}

	issues = append(issues, parseSEOField(fields, &cfg.SEO)...)
	if strictPalette {
		issues = append(issues, validatePalette(cfg, invalid)...)
	}
	if len(issues) > 0 {
		return Config{}, newValidationError(issues)
	}
	return cfg, nil
}

// upgrade checks schema_version and rejects unsupported versions without
// keeping migration paths for unimplemented future schemas.
func upgrade(fields map[string]json.RawMessage) (int, *Issue) {
	rawVer, ok := fields["schema_version"]
	if !ok {
		return 0, unsupportedVersionIssue("schema_version wajib diisi dengan nilai 1.")
	}
	var ver int
	if err := json.Unmarshal(rawVer, &ver); err != nil || ver != SchemaVersion {
		return 0, unsupportedVersionIssue(fmt.Sprintf("Versi skema %s tidak didukung; versi saat ini %d.",
			strings.TrimSpace(string(rawVer)), SchemaVersion))
	}
	return ver, nil
}

func unsupportedVersionIssue(msg string) *Issue {
	return &Issue{Path: "schema_version", Code: CodeUnsupportedSchemaVersion, Message: msg}
}

func parseThemeField(fields map[string]json.RawMessage, dst map[string]string) ([]Issue, map[string]bool) {
	invalid := map[string]bool{}
	rawTheme, ok := fields["theme"]
	if !ok {
		return []Issue{{Path: "theme", Code: CodeInvalidType, Message: "theme wajib berupa objek."}}, invalid
	}
	entries, issues := decodeStrictObject(rawTheme, "theme")
	if entries == nil {
		return issues, invalid
	}
	for _, k := range sortedKeys(entries) {
		if !isEditableToken(k) {
			issues = append(issues, unknownFieldIssue("theme."+k))
			continue
		}
		var rawVal string
		if err := json.Unmarshal(entries[k], &rawVal); err != nil {
			invalid[k] = true
			issues = append(issues, invalidHexIssue("theme."+k, string(entries[k])))
			continue
		}
		val, issue := validateHexValue("theme."+k, rawVal)
		if issue != nil {
			invalid[k] = true
			issues = append(issues, *issue)
			continue
		}
		dst[k] = val
	}
	return issues, invalid
}

func parseSEOField(fields map[string]json.RawMessage, seo *SEO) []Issue {
	rawSEO, ok := fields["seo"]
	if !ok {
		return []Issue{{Path: "seo", Code: CodeInvalidType, Message: "seo wajib berupa objek."}}
	}
	entries, issues := decodeStrictObject(rawSEO, "seo")
	if entries == nil {
		return issues
	}
	for _, k := range sortedKeys(entries) {
		if k != "title" && k != "description" {
			issues = append(issues, unknownFieldIssue("seo."+k))
			continue
		}
		var rawVal string
		if err := json.Unmarshal(entries[k], &rawVal); err != nil {
			issues = append(issues, Issue{
				Path:    "seo." + k,
				Code:    CodeInvalidType,
				Message: fmt.Sprintf("seo.%s wajib berupa teks.", k),
			})
			continue
		}
		maxRunes := maxSEOTitleRunes
		if k == "description" {
			maxRunes = maxSEODescriptionRunes
		}
		val, issue := validateSEOField("seo."+k, rawVal, maxRunes)
		if issue != nil {
			issues = append(issues, *issue)
			continue
		}
		if k == "title" {
			seo.Title = val
			continue
		}
		seo.Description = val
	}
	return issues
}

func validateHexValue(path, value string) (string, *Issue) {
	if !hexColorPattern.MatchString(value) {
		issue := invalidHexIssue(path, value)
		return "", &issue
	}
	return strings.ToLower(value), nil
}

func invalidHexIssue(path, value string) Issue {
	return Issue{
		Path:    path,
		Code:    CodeInvalidHex,
		Message: fmt.Sprintf("%s harus berupa warna hex 6 digit seperti #1c6b45, bukan %q.", path, value),
	}
}

func isDisallowedSEORune(r rune) bool {
	if unicode.IsControl(r) {
		return true
	}
	switch r {
	case '\u061c', '\u200e', '\u200f', '\u2028', '\u2029',
		'\u202a', '\u202b', '\u202c', '\u202d', '\u202e',
		'\u2066', '\u2067', '\u2068', '\u2069':
		return true
	default:
		return false
	}
}

func validateSEOField(path, raw string, maxRunes int) (string, *Issue) {
	if strings.ContainsFunc(raw, isDisallowedSEORune) {
		return "", &Issue{
			Path:    path,
			Code:    CodeInvalidText,
			Message: fmt.Sprintf("%s tidak boleh memuat baris baru atau karakter kontrol.", path),
		}
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", &Issue{
			Path:    path,
			Code:    CodeInvalidText,
			Message: fmt.Sprintf("%s tidak boleh kosong.", path),
		}
	}
	if utf8.RuneCountInString(trimmed) > maxRunes {
		return "", &Issue{
			Path:    path,
			Code:    CodeTooLong,
			Message: fmt.Sprintf("%s maksimal %d karakter.", path, maxRunes),
		}
	}
	return trimmed, nil
}

func unknownFieldIssue(path string) Issue {
	return Issue{
		Path:    path,
		Code:    CodeUnknownField,
		Message: fmt.Sprintf("Kolom %s tidak dikenal.", path),
	}
}

func newValidationError(issues []Issue) *ValidationError {
	return &ValidationError{
		Message: fmt.Sprintf("Tema belum bisa disimpan. Perbaiki %d masalah.", len(issues)),
		Issues:  issues,
	}
}

// decodeStrictObject parses a JSON object while rejecting duplicate keys,
// non-object values, and any trailing data after the closing brace.
// Duplicate-key issues are returned alongside the decoded map (keeping the
// first value) so callers still validate other fields in the same object.
func decodeStrictObject(raw []byte, prefix string) (map[string]json.RawMessage, []Issue) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, []Issue{{Path: prefix, Code: CodeInvalidJSON, Message: "Format JSON tidak valid."}}
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil, []Issue{{Path: prefix, Code: CodeInvalidType, Message: "Nilai wajib berupa objek JSON."}}
	}

	out := map[string]json.RawMessage{}
	var issues []Issue
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, []Issue{{Path: prefix, Code: CodeInvalidJSON, Message: "Format JSON tidak valid."}}
		}
		key, _ := keyTok.(string)
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return nil, []Issue{{Path: path, Code: CodeInvalidJSON, Message: "Format JSON tidak valid."}}
		}
		if _, dup := out[key]; dup {
			issues = append(issues, Issue{
				Path:    path,
				Code:    CodeDuplicateKey,
				Message: fmt.Sprintf("Kunci %s muncul lebih dari sekali.", path),
			})
			continue
		}
		out[key] = val
	}

	if _, err := dec.Token(); err != nil {
		return nil, []Issue{{Path: prefix, Code: CodeInvalidJSON, Message: "Format JSON tidak valid."}}
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, []Issue{{Path: prefix, Code: CodeTrailingData, Message: "Data tambahan setelah objek JSON tidak diizinkan."}}
	}
	return out, issues
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
