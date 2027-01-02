package storefront

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func strPtr(s string) *string { return &s }

func requireValidationError(t *testing.T, err error) *ValidationError {
	t.Helper()
	var verr *ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
	return verr
}

func findIssue(issues []Issue, path, code string) (Issue, bool) {
	for _, iss := range issues {
		if iss.Path == path && iss.Code == code {
			return iss, true
		}
	}
	return Issue{}, false
}

func findContrastIssue(issues []Issue, path, against string) (Issue, bool) {
	for _, iss := range issues {
		if iss.Path == path && iss.Code == "contrast" && iss.Against == against {
			return iss, true
		}
	}
	return Issue{}, false
}

func TestDefaultPassesAndEmptyCSS(t *testing.T) {
	def := Default()
	if def.SchemaVersion != SchemaVersion {
		t.Fatalf("SchemaVersion = %d, want %d", def.SchemaVersion, SchemaVersion)
	}
	if got := CSS(def); got != "" {
		t.Fatalf("CSS(Default()) = %q, want empty", got)
	}

	raw, err := json.Marshal(def)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse(Default()) failed: %v", err)
	}
	if !reflect.DeepEqual(parsed, def) {
		t.Fatalf("parsed default = %+v, want %+v", parsed, def)
	}

	resolved := Resolve(def)
	want := map[string]string{
		"background":           "#faf9f4",
		"foreground":           "#163a35",
		"card":                 "#ffffff",
		"card_foreground":      "#163a35",
		"popover":              "#ffffff",
		"popover_foreground":   "#163a35",
		"primary":              "#1c6b45",
		"primary_foreground":   "#ffffff",
		"primary_deep":         "#0f4028",
		"secondary":            "#f1eee4",
		"secondary_foreground": "#163a35",
		"muted":                "#f1eee4",
		"muted_foreground":     "#52665e",
		"accent":               "#e9f2ec",
		"accent_foreground":    "#0f4028",
		"brass":                "#866320",
		"gold":                 "#caa65c",
		"border":               "#e4dfd0",
		"input":                "#7d8e86",
		"ring":                 "#1c6b45",
	}
	if !reflect.DeepEqual(resolved, want) {
		t.Fatalf("Resolve(Default()) mismatch:\ngot:  %v\nwant: %v", resolved, want)
	}
}

func TestCSSFormatting(t *testing.T) {
	cfg := Default()
	cfg.Theme["primary"] = "#1D5F8A"
	css := CSS(cfg)
	if !strings.HasPrefix(css, "html .light-scope{") || !strings.HasSuffix(css, "}") {
		t.Fatalf("unexpected CSS wrapper: %q", css)
	}
	for _, needle := range []string{"--primary:#1d5f8a;", "--primary-deep:#0f4028;", "--background:#faf9f4;"} {
		if !strings.Contains(css, needle) {
			t.Fatalf("CSS missing %q: %s", needle, css)
		}
	}
}

func TestBluePalettePasses(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "v1-blue.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Parse(raw)
	if err != nil {
		t.Fatalf("blue palette failed: %v", err)
	}
	if cfg.Theme["primary"] != "#1d5f8a" || cfg.SEO.Title != "Kajian Akhir Pekan" {
		t.Fatalf("unexpected blue config: %+v", cfg)
	}
}

func TestContrastAndGroupViolations(t *testing.T) {
	t.Run("primary too light", func(t *testing.T) {
		_, err := Parse([]byte(`{"schema_version":1,"theme":{"primary":"#7fc8a0"},"seo":{}}`))
		verr := requireValidationError(t, err)
		iss, ok := findContrastIssue(verr.Issues, "theme.primary", "primary_foreground")
		if !ok {
			t.Fatalf("missing contrast issue for theme.primary against primary_foreground: %+v", verr.Issues)
		}
		if iss.Measured == nil || math.Abs(*iss.Measured-1.97) > 0.01 {
			t.Fatalf("unexpected contrast issue: %+v", iss)
		}
		wantMsg := "Teks putih di atas primary hanya 1,97:1. Minimal 4,5:1; pilih warna lebih gelap."
		if iss.Message != wantMsg {
			t.Fatalf("message = %q, want %q", iss.Message, wantMsg)
		}
	})

	t.Run("accent not pastel", func(t *testing.T) {
		_, err := Parse([]byte(`{"schema_version":1,"theme":{"accent":"#2e9663"},"seo":{}}`))
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "theme.accent", "not_pastel"); !ok {
			t.Fatalf("missing not_pastel issue for theme.accent: %+v", verr.Issues)
		}
	})

	t.Run("two issues returned together", func(t *testing.T) {
		_, err := Parse([]byte(`{"schema_version":1,"theme":{"primary":"#7fc8a0","accent":"#2e9663"},"seo":{}}`))
		verr := requireValidationError(t, err)
		if _, ok := findContrastIssue(verr.Issues, "theme.primary", "primary_foreground"); !ok {
			t.Fatalf("missing contrast issue against primary_foreground: %+v", verr.Issues)
		}
		if _, ok := findIssue(verr.Issues, "theme.accent", "not_pastel"); !ok {
			t.Fatalf("missing not_pastel issue: %+v", verr.Issues)
		}
	})

	t.Run("surface too dark", func(t *testing.T) {
		_, err := Parse([]byte(`{"schema_version":1,"theme":{"background":"#333333"},"seo":{}}`))
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "theme.background", "surface_too_dark"); !ok {
			t.Fatalf("missing surface_too_dark: %+v", verr.Issues)
		}
	})

	t.Run("solid out of range", func(t *testing.T) {
		_, err := Parse([]byte(`{"schema_version":1,"theme":{"primary":"#050505"},"seo":{}}`))
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "theme.primary", "not_solid"); !ok {
			t.Fatalf("missing not_solid: %+v", verr.Issues)
		}
	})
}

func TestInvalidHexRejected(t *testing.T) {
	badValues := []string{
		"red",
		"#fff",
		"linear-gradient(#000, #fff)",
		"#1c6b45;}</style>",
	}
	for _, bad := range badValues {
		t.Run(bad, func(t *testing.T) {
			raw, _ := json.Marshal(map[string]any{
				"schema_version": 1,
				"theme":          map[string]string{"primary": bad},
				"seo":            map[string]string{},
			})
			_, err := Parse(raw)
			verr := requireValidationError(t, err)
			if _, ok := findIssue(verr.Issues, "theme.primary", "invalid_hex"); !ok {
				t.Fatalf("expected invalid_hex for %q, got %+v", bad, verr.Issues)
			}
			_, loadErr := Load(raw)
			loadVerr := requireValidationError(t, loadErr)
			if _, ok := findIssue(loadVerr.Issues, "theme.primary", "invalid_hex"); !ok {
				t.Fatalf("Load expected invalid_hex for %q, got %+v", bad, loadVerr.Issues)
			}
		})
	}
}

func TestStrictParsingConstraints(t *testing.T) {
	t.Run("unknown fields", func(t *testing.T) {
		_, err := Parse([]byte(`{"schema_version":1,"extra":true,"theme":{"primary_foreground":"#000000"},"seo":{"keywords":"x"}}`))
		verr := requireValidationError(t, err)
		for _, path := range []string{"extra", "theme.primary_foreground", "seo.keywords"} {
			if _, ok := findIssue(verr.Issues, path, "unknown_field"); !ok {
				t.Fatalf("missing unknown_field for %s: %+v", path, verr.Issues)
			}
		}
	})

	t.Run("oversized payload", func(t *testing.T) {
		raw := append([]byte(`{"schema_version":1,"theme":{},"seo":{"description":"`), []byte(strings.Repeat("a", MaxConfigBytes))...)
		raw = append(raw, []byte(`"}}`)...)
		_, err := Parse(raw)
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "", "too_long"); !ok {
			t.Fatalf("missing too_long: %+v", verr.Issues)
		}
	})

	t.Run("unsupported schema version", func(t *testing.T) {
		_, err := Parse([]byte(`{"schema_version":2,"theme":{},"seo":{}}`))
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "schema_version", "unsupported_schema_version"); !ok {
			t.Fatalf("missing unsupported_schema_version: %+v", verr.Issues)
		}
	})

	t.Run("duplicate key rejected", func(t *testing.T) {
		_, err := Parse([]byte(`{"schema_version":1,"theme":{"primary":"#1c6b45","primary":"#0f4028"},"seo":{}}`))
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "theme.primary", "duplicate_key"); !ok {
			t.Fatalf("missing duplicate_key: %+v", verr.Issues)
		}
	})

	t.Run("trailing data rejected", func(t *testing.T) {
		_, err := Parse([]byte(`{"schema_version":1,"theme":{},"seo":{}} {}`))
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "", "trailing_data"); !ok {
			t.Fatalf("missing trailing_data: %+v", verr.Issues)
		}
	})

	t.Run("seo trims and rejects controls", func(t *testing.T) {
		cfg, err := Parse([]byte(`{"schema_version":1,"theme":{},"seo":{"title":"  Judul Acara  "}}`))
		if err != nil || cfg.SEO.Title != "Judul Acara" {
			t.Fatalf("seo trim failed: cfg=%+v err=%v", cfg, err)
		}
		_, err = Parse([]byte(`{"schema_version":1,"theme":{},"seo":{"title":"Baris\nKedua"}}`))
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "seo.title", "invalid_text"); !ok {
			t.Fatalf("missing invalid_text for newline: %+v", verr.Issues)
		}
		_, err = Parse([]byte(`{"schema_version":1,"theme":{},"seo":{"title":"Judul\n"}}`))
		verr = requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "seo.title", "invalid_text"); !ok {
			t.Fatalf("missing invalid_text for trailing newline: %+v", verr.Issues)
		}
	})
}

func TestLoadAllowsContrastFailure(t *testing.T) {
	raw := []byte(`{"schema_version":1,"theme":{"primary":"#7FC8A0"},"seo":{}}`)
	cfg, err := Load(raw)
	if err != nil {
		t.Fatalf("Load failed on contrast-violating valid hex: %v", err)
	}
	if cfg.Theme["primary"] != "#7fc8a0" {
		t.Fatalf("expected lowercased hex, got %q", cfg.Theme["primary"])
	}
}

func TestApplyPatch(t *testing.T) {
	base := Default()
	base.Theme["primary"] = "#1d5f8a"
	base.Theme["brass"] = "#7a5a1c"
	base.SEO = SEO{Title: "Judul Awal", Description: "Deskripsi Awal"}

	next, err := Apply(base, Patch{
		Theme: map[string]*string{
			"primary": nil,
			"gold":    strPtr("#D2B066"),
		},
		SEO: map[string]*string{
			"title": nil,
		},
	})
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}
	if _, exists := next.Theme["primary"]; exists {
		t.Fatalf("primary should be cleared to default: %+v", next.Theme)
	}
	if next.Theme["brass"] != "#7a5a1c" || next.Theme["gold"] != "#d2b066" {
		t.Fatalf("unexpected theme after patch: %+v", next.Theme)
	}
	if next.SEO.Title != "" || next.SEO.Description != "Deskripsi Awal" {
		t.Fatalf("unexpected seo after patch: %+v", next.SEO)
	}
	if base.Theme["primary"] != "#1d5f8a" {
		t.Fatal("Apply mutated base.Theme")
	}
}

func TestExportImportRoundTrip(t *testing.T) {
	cfg := Default()
	cfg.Theme["primary"] = "#1D5F8A"
	cfg.SEO.Title = "Kajian"
	now := time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)

	doc := Export(cfg, "1.2.3", now)
	if doc.Format != DocumentFormat || doc.SchemaVersion != SchemaVersion || doc.AppVersion != "1.2.3" {
		t.Fatalf("unexpected doc metadata: %+v", doc)
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Import(raw)
	if err != nil {
		t.Fatalf("Import failed: %v", err)
	}
	if got.Theme["primary"] != "#1d5f8a" || got.SEO.Title != "Kajian" {
		t.Fatalf("round-trip mismatch: %+v", got)
	}

	_, err = Import([]byte(`{"format":"other","schema_version":1,"config":{"schema_version":1,"theme":{},"seo":{}}}`))
	verr := requireValidationError(t, err)
	if _, ok := findIssue(verr.Issues, "format", "unsupported_format"); !ok {
		t.Fatalf("expected unsupported_format, got %+v", verr.Issues)
	}

	_, err = Import([]byte(`{"schema_version":1,"theme":{},"seo":{}}`))
	verr = requireValidationError(t, err)
	if _, ok := findIssue(verr.Issues, "format", "unsupported_format"); !ok {
		t.Fatalf("expected bare config rejected by Import, got %+v", verr.Issues)
	}
}

func TestTestdataV1Examples(t *testing.T) {
	matches, err := filepath.Glob(filepath.Join("testdata", "v1-*.json"))
	if err != nil || len(matches) == 0 {
		t.Fatalf("no v1 testdata examples found: %v", err)
	}
	for _, path := range matches {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Parse(raw); err != nil {
				t.Fatalf("Parse(%s) failed: %v", path, err)
			}
		})
	}
}

func TestJSONSchemaMatchesTokens(t *testing.T) {
	var schema map[string]any
	if err := json.Unmarshal(JSONSchema(), &schema); err != nil {
		t.Fatalf("invalid JSON schema: %v", err)
	}
	props := schema["properties"].(map[string]any)
	themeProps := props["theme"].(map[string]any)["properties"].(map[string]any)
	if len(themeProps) != len(spec.Tokens) {
		t.Fatalf("schema has %d theme tokens, want %d", len(themeProps), len(spec.Tokens))
	}
	for _, tok := range spec.Tokens {
		if _, ok := themeProps[tok.Name]; !ok {
			t.Fatalf("schema missing theme token %q", tok.Name)
		}
	}
	measures := Measure(Default())
	if len(measures) != len(spec.Contrast) {
		t.Fatalf("Measure returned %d entries, want %d", len(measures), len(spec.Contrast))
	}
	required := schema["required"].([]any)
	if !slices.Equal([]string{required[0].(string), required[1].(string), required[2].(string)}, []string{"schema_version", "theme", "seo"}) {
		t.Fatalf("unexpected required keys: %v", required)
	}
}
