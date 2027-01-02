package storefront

import (
	"math"
	"strings"
	"testing"
)

func TestAllContrastRulesAndDefaultRatios(t *testing.T) {
	want := []Contrast{
		{Foreground: "foreground", Background: "background", Required: 4.5, Ratio: 11.78},
		{Foreground: "foreground", Background: "card", Required: 4.5, Ratio: 12.42},
		{Foreground: "foreground", Background: "muted", Required: 4.5, Ratio: 10.70},
		{Foreground: "foreground", Background: "accent", Required: 4.5, Ratio: 10.87},
		{Foreground: "foreground", Background: "success_soft", Required: 4.5, Ratio: 10.35},
		{Foreground: "foreground", Background: "info_soft", Required: 4.5, Ratio: 10.30},
		{Foreground: "foreground", Background: "warning_soft", Required: 4.5, Ratio: 10.20},
		{Foreground: "muted_foreground", Background: "background", Required: 4.5, Ratio: 5.82},
		{Foreground: "muted_foreground", Background: "card", Required: 4.5, Ratio: 6.14},
		{Foreground: "muted_foreground", Background: "muted", Required: 4.5, Ratio: 5.29},
		{Foreground: "muted_foreground", Background: "accent", Required: 4.5, Ratio: 5.37},
		{Foreground: "primary", Background: "background", Required: 4.5, Ratio: 6.15},
		{Foreground: "primary", Background: "card", Required: 4.5, Ratio: 6.48},
		{Foreground: "primary", Background: "muted", Required: 4.5, Ratio: 5.59},
		{Foreground: "primary", Background: "accent", Required: 4.5, Ratio: 5.67},
		{Foreground: "accent_foreground", Background: "background", Required: 4.5, Ratio: 11.16},
		{Foreground: "accent_foreground", Background: "card", Required: 4.5, Ratio: 11.77},
		{Foreground: "accent_foreground", Background: "muted", Required: 4.5, Ratio: 10.14},
		{Foreground: "accent_foreground", Background: "accent", Required: 4.5, Ratio: 10.30},
		{Foreground: "primary_foreground", Background: "primary", Required: 4.5, Ratio: 6.48},
		{Foreground: "primary_foreground", Background: "primary_deep", Required: 4.5, Ratio: 11.77},
		{Foreground: "primary_foreground/80", Background: "primary_deep", Required: 4.5, Ratio: 8.14},
		{Foreground: "primary_foreground", Background: "primary/90 over background", Required: 4.5, Ratio: 5.24},
		{Foreground: "primary_foreground", Background: "primary/90 over card", Required: 4.5, Ratio: 5.17},
		{Foreground: "accent", Background: "primary_deep", Required: 4.5, Ratio: 10.30},
		{Foreground: "brass", Background: "background", Required: 4.5, Ratio: 5.22},
		{Foreground: "brass", Background: "card", Required: 4.5, Ratio: 5.50},
		{Foreground: "success", Background: "background", Required: 4.5, Ratio: 6.15},
		{Foreground: "success", Background: "card", Required: 4.5, Ratio: 6.48},
		{Foreground: "warning", Background: "background", Required: 4.5, Ratio: 6.99},
		{Foreground: "warning", Background: "card", Required: 4.5, Ratio: 7.36},
		{Foreground: "info", Background: "background", Required: 4.5, Ratio: 6.66},
		{Foreground: "info", Background: "card", Required: 4.5, Ratio: 7.02},
		{Foreground: "destructive", Background: "background", Required: 4.5, Ratio: 5.55},
		{Foreground: "destructive", Background: "card", Required: 4.5, Ratio: 5.85},
		{Foreground: "destructive", Background: "muted", Required: 4.5, Ratio: 5.04},
		{Foreground: "ring", Background: "background", Required: 3, Ratio: 6.15},
		{Foreground: "ring", Background: "card", Required: 3, Ratio: 6.48},
		{Foreground: "ring", Background: "muted", Required: 3, Ratio: 5.59},
		{Foreground: "input", Background: "background", Required: 3, Ratio: 3.27},
		{Foreground: "input", Background: "card", Required: 3, Ratio: 3.45},
		{Foreground: "gold", Background: "primary_deep", Required: 3, Ratio: 5.11},
	}

	got := Measure(Default())
	if len(got) != len(want) {
		t.Fatalf("Measure returned %d pairs, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Foreground != want[i].Foreground || got[i].Background != want[i].Background {
			t.Fatalf("pair %d mismatch: got %s on %s, want %s on %s",
				i, got[i].Foreground, got[i].Background, want[i].Foreground, want[i].Background)
		}
		if got[i].Required != want[i].Required {
			t.Fatalf("pair %d (%s on %s) required = %.1f, want %.1f",
				i, got[i].Foreground, got[i].Background, got[i].Required, want[i].Required)
		}
		if math.Abs(got[i].Ratio-want[i].Ratio) > 0.01 {
			t.Fatalf("pair %d (%s on %s) ratio = %.2f, want %.2f (±0.01)",
				i, got[i].Foreground, got[i].Background, got[i].Ratio, want[i].Ratio)
		}
	}
}

func TestIsolatedGroupThresholds(t *testing.T) {
	tests := []struct {
		name  string
		token string
		hex   string
		code  string
	}{
		{name: "surface too dark (L=0.919, C=0.009)", token: "background", hex: "#e0e6e1", code: CodeSurfaceTooDark},
		{name: "surface too vivid (L=0.951, C=0.046)", token: "background", hex: "#f0f2cf", code: CodeSurfaceTooDark},
		{name: "pastel too dark (L=0.870, C=0.009)", token: "muted", hex: "#d0d6d1", code: CodeNotPastel},
		{name: "pastel too vivid (L=0.930, C=0.075)", token: "accent", hex: "#eaedb3", code: CodeNotPastel},
		{name: "solid too dark (L=0.152, C=0.020)", token: "primary", hex: "#060e07", code: CodeNotSolid},
		{name: "solid too light (L=0.649, C=0.080)", token: "primary", hex: "#6b9d75", code: CodeNotSolid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw := `{"schema_version":1,"theme":{"` + tc.token + `":"` + tc.hex + `"},"seo":{}}`
			_, err := Parse([]byte(raw))
			verr := requireValidationError(t, err)
			if _, ok := findIssue(verr.Issues, "theme."+tc.token, tc.code); !ok {
				t.Fatalf("expected %s for theme.%s=%s, got %+v", tc.code, tc.token, tc.hex, verr.Issues)
			}
		})
	}
}

func TestFullCSSOrderAndContent(t *testing.T) {
	cfg := Default()
	cfg.Theme["primary"] = "#1D5F8A"
	cfg.Theme["primary_deep"] = "#0F3554"

	want := "html .light-scope{" +
		"--background:#faf9f4;" +
		"--foreground:#163a35;" +
		"--card:#ffffff;" +
		"--card-foreground:#163a35;" +
		"--popover:#ffffff;" +
		"--popover-foreground:#163a35;" +
		"--primary:#1d5f8a;" +
		"--primary-foreground:#ffffff;" +
		"--primary-deep:#0f3554;" +
		"--secondary:#f1eee4;" +
		"--secondary-foreground:#163a35;" +
		"--muted:#f1eee4;" +
		"--muted-foreground:#52665e;" +
		"--accent:#e9f2ec;" +
		"--accent-foreground:#0f4028;" +
		"--brass:#866320;" +
		"--gold:#caa65c;" +
		"--border:#e4dfd0;" +
		"--input:#7d8e86;" +
		"--ring:#1c6b45;" +
		"}"
	if got := CSS(cfg); got != want {
		t.Fatalf("CSS mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}

func TestApplyValidatesBaseWithoutPanic(t *testing.T) {
	t.Run("invalid short hex in base does not panic", func(t *testing.T) {
		base := Default()
		base.Theme["primary"] = "red"
		_, err := Apply(base, Patch{})
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "theme.primary", CodeInvalidHex); !ok {
			t.Fatalf("expected invalid_hex for base theme.primary, got %+v", verr.Issues)
		}
	})

	t.Run("injection and unknown key in base are rejected", func(t *testing.T) {
		base := Default()
		base.Theme["gold"] = "#caa65c;}</style>"
		base.Theme["zzz"] = "q"
		_, err := Apply(base, Patch{})
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "theme.gold", CodeInvalidHex); !ok {
			t.Fatalf("expected invalid_hex for base theme.gold, got %+v", verr.Issues)
		}
		if _, ok := findIssue(verr.Issues, "theme.zzz", CodeUnknownField); !ok {
			t.Fatalf("expected unknown_field for base theme.zzz, got %+v", verr.Issues)
		}
	})

	t.Run("oversized seo title in base is rejected", func(t *testing.T) {
		base := Default()
		base.SEO.Title = strings.Repeat("a", 99)
		_, err := Apply(base, Patch{})
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "seo.title", CodeTooLong); !ok {
			t.Fatalf("expected too_long for base seo.title, got %+v", verr.Issues)
		}
	})

	t.Run("oversized seo description in base is rejected and clearable", func(t *testing.T) {
		base := Default()
		base.SEO.Description = strings.Repeat("d", 201)
		_, err := Apply(base, Patch{})
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "seo.description", CodeTooLong); !ok {
			t.Fatalf("expected too_long for base seo.description, got %+v", verr.Issues)
		}
		fixed, err := Apply(base, Patch{SEO: map[string]*string{"description": nil}})
		if err != nil {
			t.Fatalf("expected patch to clear oversized base seo.description, got: %v", err)
		}
		if fixed.SEO.Description != "" {
			t.Fatalf("description should be cleared, got %q", fixed.SEO.Description)
		}
	})

	t.Run("patch can repair or clear broken base values", func(t *testing.T) {
		base := Default()
		base.Theme["primary"] = "red"
		base.Theme["gold"] = "#caa65c;}</style>"
		base.SEO.Title = strings.Repeat("a", 99)

		fixed, err := Apply(base, Patch{
			Theme: map[string]*string{
				"primary": strPtr("#1d5f8a"),
				"gold":    nil,
			},
			SEO: map[string]*string{
				"title": nil,
			},
		})
		if err != nil {
			t.Fatalf("expected patch to repair broken base, got: %v", err)
		}
		if fixed.Theme["primary"] != "#1d5f8a" || fixed.SEO.Title != "" {
			t.Fatalf("unexpected repaired config: %+v", fixed)
		}
		if _, exists := fixed.Theme["gold"]; exists {
			t.Fatalf("gold should have been cleared: %+v", fixed.Theme)
		}
	})

	t.Run("unknown key in base can be deleted via patch", func(t *testing.T) {
		base := Default()
		base.Theme["zzz"] = "q"
		fixed, err := Apply(base, Patch{Theme: map[string]*string{"zzz": nil}})
		if err != nil {
			t.Fatalf("expected patch nil to remove unknown base key, got: %v", err)
		}
		if _, exists := fixed.Theme["zzz"]; exists {
			t.Fatalf("unknown key zzz should be deleted: %+v", fixed.Theme)
		}
		_, err = Apply(Default(), Patch{Theme: map[string]*string{"zzz": nil}})
		verr := requireValidationError(t, err)
		if _, ok := findIssue(verr.Issues, "theme.zzz", CodeUnknownField); !ok {
			t.Fatalf("expected unknown_field for absent key zzz: nil, got %+v", verr.Issues)
		}
	})
}

func TestDuplicateKeyDoesNotHideOtherErrors(t *testing.T) {
	raw := []byte(`{"schema_version":1,"theme":{"gold":"#caa65c","gold":"#caa65c","primary":"red"},"seo":{}}`)
	_, err := Parse(raw)
	verr := requireValidationError(t, err)
	if _, ok := findIssue(verr.Issues, "theme.gold", CodeDuplicateKey); !ok {
		t.Fatalf("missing duplicate_key for theme.gold: %+v", verr.Issues)
	}
	if _, ok := findIssue(verr.Issues, "theme.primary", CodeInvalidHex); !ok {
		t.Fatalf("missing invalid_hex for theme.primary: %+v", verr.Issues)
	}
}

func TestSEORejectsUnicodeSeparatorsAndBidiControls(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field string
		val   string
	}{
		{name: "line separator", field: "title", val: "a\u2028b"},
		{name: "paragraph separator", field: "title", val: "a\u2029b"},
		{name: "arabic letter mark title", field: "title", val: "a\u061cb"},
		{name: "arabic letter mark description", field: "description", val: "a\u061cb"},
		{name: "bidi override", field: "title", val: "a\u202eb"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := `{"schema_version":1,"theme":{},"seo":{"` + tc.field + `":"` + tc.val + `"}}`
			_, err := Parse([]byte(raw))
			verr := requireValidationError(t, err)
			if _, ok := findIssue(verr.Issues, "seo."+tc.field, CodeInvalidText); !ok {
				t.Fatalf("expected invalid_text for %s, got %+v", tc.name, verr.Issues)
			}
		})
	}
}

func TestContrastMessageRoundingAndLanguage(t *testing.T) {
	t.Run("near threshold floors below required", func(t *testing.T) {
		_, err := Parse([]byte(`{"schema_version":1,"theme":{"muted_foreground":"#6064b9"},"seo":{}}`))
		verr := requireValidationError(t, err)
		iss, ok := findContrastIssue(verr.Issues, "theme.muted_foreground", "muted")
		if !ok {
			t.Fatalf("expected contrast issue for muted_foreground on muted: %+v", verr.Issues)
		}
		if iss.Measured == nil || *iss.Measured != 4.49 {
			t.Fatalf("measured = %v, want 4.49", iss.Measured)
		}
		if !strings.Contains(iss.Message, "hanya 4,49:1. Minimal 4,5:1") {
			t.Fatalf("unexpected message: %q", iss.Message)
		}
	})

	t.Run("blended endpoint message uses Indonesian", func(t *testing.T) {
		_, err := Parse([]byte(`{"schema_version":1,"theme":{"primary":"#7fc8a0"},"seo":{}}`))
		verr := requireValidationError(t, err)
		var hoverMsg string
		for _, iss := range verr.Issues {
			if iss.Path == "theme.primary" && iss.Code == CodeContrast && strings.Contains(iss.Message, "90% di atas background") {
				hoverMsg = iss.Message
				break
			}
		}
		if hoverMsg == "" {
			t.Fatalf("missing Indonesian hover contrast message: %+v", verr.Issues)
		}
		if strings.Contains(strings.ToLower(hoverMsg), " over ") {
			t.Fatalf("message still contains English 'over': %q", hoverMsg)
		}
	})
}
