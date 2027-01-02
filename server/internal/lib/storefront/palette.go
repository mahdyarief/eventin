package storefront

import (
	"fmt"
	"math"
	"strings"

	"eventin/internal/lib/colors"
)

// Measure returns every configured contrast check for c with Ratio rounded to
// two decimal places for display.
func Measure(c Config) []Contrast {
	palette := fullPalette(c)
	out := make([]Contrast, len(spec.Contrast))
	for i, rule := range spec.Contrast {
		fgHex, bgHex := resolvePairColors(palette, rule)
		out[i] = Contrast{
			Foreground: formatRuleEndpoint(rule.Foreground, rule.FgAlpha, ""),
			Background: formatRuleEndpoint(rule.Background, rule.BgAlpha, rule.BgUnder),
			Ratio:      roundTwoDecimals(colors.Contrast(fgHex, bgHex)),
			Required:   rule.Min,
		}
	}
	return out
}

func fullPalette(c Config) map[string]string {
	resolved := Resolve(c)
	palette := make(map[string]string, len(resolved)+len(spec.Status))
	for k, v := range resolved {
		palette[k] = v
	}
	for k, v := range spec.Status {
		palette[k] = strings.ToLower(v)
	}
	return palette
}

func resolvePairColors(palette map[string]string, rule contrastRule) (fg, bg string) {
	fg = palette[rule.Foreground]
	bg = palette[rule.Background]
	if rule.BgAlpha > 0 && rule.BgAlpha < 1 && rule.BgUnder != "" {
		bg = colors.Blend(bg, palette[rule.BgUnder], rule.BgAlpha)
	}
	if rule.FgAlpha > 0 && rule.FgAlpha < 1 {
		fg = colors.Blend(fg, bg, rule.FgAlpha)
	}
	return fg, bg
}

func formatRuleEndpoint(name string, alpha float64, under string) string {
	if alpha <= 0 || alpha >= 1 {
		return name
	}
	pct := int(math.Round(alpha * 100))
	if under != "" {
		return fmt.Sprintf("%s/%d over %s", name, pct, under)
	}
	return fmt.Sprintf("%s/%d", name, pct)
}

func validatePalette(c Config, invalid map[string]bool) []Issue {
	palette := fullPalette(c)
	var issues []Issue
	issues = append(issues, checkGroups(palette, invalid)...)
	issues = append(issues, checkContrasts(palette, invalid)...)
	return issues
}

func checkGroups(palette map[string]string, invalid map[string]bool) []Issue {
	var issues []Issue
	for _, tok := range spec.Tokens {
		if tok.Group == "free" || invalid[tok.Name] {
			continue
		}
		rule, ok := spec.Groups[tok.Group]
		if !ok {
			continue
		}
		l, ch, _ := colors.OKLCH(palette[tok.Name])
		if issue := checkTokenGroup(tok.Name, tok.Group, rule, l, ch); issue != nil {
			issues = append(issues, *issue)
		}
	}
	return issues
}

func checkTokenGroup(name, group string, rule groupRule, l, ch float64) *Issue {
	switch group {
	case "surface":
		if l >= rule.MinL && ch <= rule.MaxC {
			return nil
		}
		return &Issue{
			Path: "theme." + name,
			Code: CodeSurfaceTooDark,
			Message: fmt.Sprintf("%s harus terang dan tenang: terang minimal %s dan kepekatan maksimal %s.",
				name, formatDecimal(rule.MinL, 2), formatDecimal(rule.MaxC, 2)),
		}
	case "pastel":
		if l >= rule.MinL && ch <= rule.MaxC {
			return nil
		}
		return &Issue{
			Path: "theme." + name,
			Code: CodeNotPastel,
			Message: fmt.Sprintf("%s harus pastel: terang minimal %s dan kepekatan maksimal %s.",
				name, formatDecimal(rule.MinL, 2), formatDecimal(rule.MaxC, 2)),
		}
	case "solid":
		if l >= rule.MinL && l <= rule.MaxL {
			return nil
		}
		return &Issue{
			Path: "theme." + name,
			Code: CodeNotSolid,
			Message: fmt.Sprintf("%s harus solid sedang: terang antara %s dan %s.",
				name, formatDecimal(rule.MinL, 2), formatDecimal(rule.MaxL, 2)),
		}
	default:
		return nil
	}
}

func checkContrasts(palette map[string]string, invalid map[string]bool) []Issue {
	var issues []Issue
	for _, rule := range spec.Contrast {
		if invalid[rule.Foreground] || invalid[rule.Background] || (rule.BgUnder != "" && invalid[rule.BgUnder]) {
			continue
		}
		fgHex, bgHex := resolvePairColors(palette, rule)
		ratio := colors.Contrast(fgHex, bgHex)
		if ratio >= rule.Min {
			continue
		}
		issues = append(issues, contrastIssue(rule, ratio))
	}
	return issues
}

func contrastIssue(rule contrastRule, ratio float64) Issue {
	measured := roundFailingRatio(ratio, rule.Min)
	required := rule.Min
	target := rule.Foreground
	against := rule.Background
	if rule.Blame == "background" {
		target = rule.Background
		against = rule.Foreground
	}
	return Issue{
		Path:     "theme." + target,
		Code:     CodeContrast,
		Against:  against,
		Measured: &measured,
		Required: &required,
		Message:  formatContrastMessage(rule, measured, required),
	}
}

func formatContrastMessage(rule contrastRule, measured, required float64) string {
	fgLabel := formatEndpointLabel(rule.Foreground, rule.FgAlpha, "")
	if rule.Foreground == "primary_foreground" && rule.FgAlpha == 0 {
		fgLabel = "Teks putih"
	}
	if rule.Foreground == "primary_foreground" && rule.FgAlpha > 0 && rule.FgAlpha < 1 {
		fgLabel = fmt.Sprintf("Teks putih %d%%", int(math.Round(rule.FgAlpha*100)))
	}
	bgLabel := formatEndpointLabel(rule.Background, rule.BgAlpha, rule.BgUnder)
	hint := "pilih warna dengan kontras lebih tinggi."
	if rule.Foreground == "primary_foreground" {
		hint = "pilih warna lebih gelap."
	}
	return fmt.Sprintf("%s di atas %s hanya %s:1. Minimal %s:1; %s",
		fgLabel, bgLabel, formatDecimal(measured, 2), formatDecimal(required, 1), hint)
}

func formatEndpointLabel(name string, alpha float64, under string) string {
	if alpha <= 0 || alpha >= 1 {
		return name
	}
	pct := int(math.Round(alpha * 100))
	if under != "" {
		return fmt.Sprintf("%s (%d%% di atas %s)", name, pct, under)
	}
	return fmt.Sprintf("%s %d%%", name, pct)
}

// roundFailingRatio floors the display ratio when standard rounding would make
// a failing measurement look equal to the minimum threshold (e.g. 4.499 -> 4.49).
func roundFailingRatio(ratio, required float64) float64 {
	rounded := roundTwoDecimals(ratio)
	if rounded >= required {
		return math.Floor(ratio*100) / 100
	}
	return rounded
}

func roundTwoDecimals(v float64) float64 {
	return math.Round(v*100) / 100
}

func formatDecimal(v float64, digits int) string {
	return strings.ReplaceAll(fmt.Sprintf("%.*f", digits, v), ".", ",")
}
