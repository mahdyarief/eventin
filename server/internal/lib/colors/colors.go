// Package colors provides sRGB, WCAG contrast, OKLCH conversion, and alpha
// blending helpers for hex colors (#RRGGBB).
package colors

import (
	"fmt"
	"math"
	"strconv"
)

// Contrast returns the WCAG 2.x contrast ratio (1..21) between two valid
// #RRGGBB hex colors.
func Contrast(a, b string) float64 {
	la := luminance(a)
	lb := luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// OKLCH converts a valid #RRGGBB hex color into OKLCH (L in 0..1, chroma C,
// and hue H in degrees 0..360).
func OKLCH(hex string) (l, c, h float64) {
	r, g, b := parseLinearRGB(hex)
	lmsL := 0.4122214708*r + 0.5363325363*g + 0.0514459929*b
	lmsM := 0.2119034982*r + 0.6806995451*g + 0.1073969566*b
	lmsS := 0.0883024619*r + 0.2817188376*g + 0.6299787005*b

	lPrime := math.Cbrt(lmsL)
	mPrime := math.Cbrt(lmsM)
	sPrime := math.Cbrt(lmsS)

	l = 0.2104542553*lPrime + 0.7936177850*mPrime - 0.0040720468*sPrime
	a := 1.9779984951*lPrime - 2.4285922050*mPrime + 0.4505937099*sPrime
	bLab := 0.0259040371*lPrime + 0.7827717662*mPrime - 0.8086757660*sPrime

	c = math.Hypot(a, bLab)
	h = math.Atan2(bLab, a) * (180 / math.Pi)
	if h < 0 {
		h += 360
	}
	return l, c, h
}

// Blend composites fg over bg per sRGB channel using alpha in [0, 1] and
// returns the lowercase #rrggbb result.
func Blend(fg, bg string, alpha float64) string {
	fr, fgC, fb := parseRGB(fg)
	br, bgC, bb := parseRGB(bg)
	return fmt.Sprintf("#%02x%02x%02x",
		blendChannel(fr, br, alpha),
		blendChannel(fgC, bgC, alpha),
		blendChannel(fb, bb, alpha),
	)
}

func blendChannel(fg, bg uint8, alpha float64) uint8 {
	blended := math.Round(alpha*float64(fg) + (1-alpha)*float64(bg))
	if blended <= 0 {
		return 0
	}
	if blended >= 255 {
		return 255
	}
	return uint8(blended)
}

func luminance(hex string) float64 {
	r, g, b := parseLinearRGB(hex)
	return 0.2126*r + 0.7152*g + 0.0722*b
}

func parseLinearRGB(hex string) (r, g, b float64) {
	ru, gu, bu := parseRGB(hex)
	return linearize(ru), linearize(gu), linearize(bu)
}

func parseRGB(hex string) (r, g, b uint8) {
	rv, _ := strconv.ParseUint(hex[1:3], 16, 8)
	gv, _ := strconv.ParseUint(hex[3:5], 16, 8)
	bv, _ := strconv.ParseUint(hex[5:7], 16, 8)
	return uint8(rv), uint8(gv), uint8(bv)
}

func linearize(value uint8) float64 {
	channel := float64(value) / 255
	if channel <= 0.04045 {
		return channel / 12.92
	}
	return math.Pow((channel+0.055)/1.055, 2.4)
}
