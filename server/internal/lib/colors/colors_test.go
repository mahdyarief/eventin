package colors

import (
	"math"
	"testing"
)

func TestContrastReferences(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want float64
	}{
		{name: "white on primary", a: "#ffffff", b: "#1c6b45", want: 6.48},
		{name: "ink on ivory", a: "#163a35", b: "#faf9f4", want: 11.78},
		{name: "input on ivory", a: "#7d8e86", b: "#faf9f4", want: 3.27},
		{name: "white on light primary", a: "#ffffff", b: "#7fc8a0", want: 1.97},
		{name: "symmetric", a: "#1c6b45", b: "#ffffff", want: 6.48},
		{name: "identical", a: "#123456", b: "#123456", want: 1.00},
		{name: "black on white", a: "#000000", b: "#ffffff", want: 21.00},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Contrast(tc.a, tc.b)
			if math.Abs(got-tc.want) > 0.01 {
				t.Fatalf("Contrast(%s, %s) = %.4f, want %.2f (±0.01)", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestOKLCHReferences(t *testing.T) {
	tests := []struct {
		name  string
		hex   string
		wantL float64
		wantC float64
	}{
		{name: "primary", hex: "#1c6b45", wantL: 0.470, wantC: 0.098},
		{name: "accent", hex: "#e9f2ec", wantL: 0.953, wantC: 0.012},
		{name: "white", hex: "#ffffff", wantL: 1.000, wantC: 0.000},
		{name: "black", hex: "#000000", wantL: 0.000, wantC: 0.000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l, c, h := OKLCH(tc.hex)
			if math.Abs(l-tc.wantL) > 0.002 {
				t.Fatalf("OKLCH(%s) L = %.4f, want %.3f (±0.002)", tc.hex, l, tc.wantL)
			}
			if math.Abs(c-tc.wantC) > 0.002 {
				t.Fatalf("OKLCH(%s) C = %.4f, want %.3f (±0.002)", tc.hex, c, tc.wantC)
			}
			if h < 0 || h >= 360 {
				t.Fatalf("OKLCH(%s) H = %.4f out of [0, 360)", tc.hex, h)
			}
		})
	}
}

func TestBlend(t *testing.T) {
	tests := []struct {
		name  string
		fg    string
		bg    string
		alpha float64
		want  string
	}{
		{name: "opaque", fg: "#123456", bg: "#abcdef", alpha: 1, want: "#123456"},
		{name: "transparent", fg: "#123456", bg: "#abcdef", alpha: 0, want: "#abcdef"},
		{name: "midpoint", fg: "#000000", bg: "#ffffff", alpha: 0.5, want: "#808080"},
		{name: "white 80 over primary_deep", fg: "#ffffff", bg: "#0f4028", alpha: 0.8, want: "#cfd9d4"},
		{name: "primary 90 over background", fg: "#1c6b45", bg: "#faf9f4", alpha: 0.9, want: "#327957"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Blend(tc.fg, tc.bg, tc.alpha)
			if got != tc.want {
				t.Fatalf("Blend(%s, %s, %.2f) = %s, want %s", tc.fg, tc.bg, tc.alpha, got, tc.want)
			}
		})
	}
}
