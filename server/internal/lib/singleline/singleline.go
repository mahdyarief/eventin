// Package singleline keeps control characters out of text that ends up in an
// email subject or sender name, where a provider refuses the whole message.
package singleline

import (
	"strings"
	"unicode"
)

// breaksLine covers the control characters and Unicode's own line and
// paragraph separators. Format characters stay: emoji and Arabic need them.
func breaksLine(r rune) bool {
	return unicode.In(r, unicode.Cc, unicode.Zl, unicode.Zp)
}

// Valid reports whether s is free of line breaks and control characters.
func Valid(s string) bool {
	return !strings.ContainsFunc(s, breaksLine)
}

// Clean replaces what Valid refuses with spaces, for text stored before it was
// checked, and trims the result.
func Clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if breaksLine(r) {
			return ' '
		}
		return r
	}, s))
}
