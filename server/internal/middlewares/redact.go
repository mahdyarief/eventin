package middlewares

import (
	"regexp"
	"strings"
)

var (
	emailPattern       = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}`)
	jwtPattern         = regexp.MustCompile(`\beyJ[A-Za-z0-9_\-]+\.[A-Za-z0-9_\-]+\.[A-Za-z0-9_\-]+\b`)
	kvTokenPattern     = regexp.MustCompile(`(?i)\b(token|qr_token|qr|ticket_token|ticket_code|access_token|refresh_token|authorization|sig|signature|secret)\s*([=:])\s*(?:bearer\s+)?["']?([A-Za-z0-9_\-.~+/=]{6,})["']?`)
	bearerPattern      = regexp.MustCompile(`(?i)\bbearer\s+[A-Za-z0-9_\-.~+/=]{8,}`)
	privateURLPattern  = regexp.MustCompile(`(?i)(https?://[^\s"'<>]+)\?([^\s"'<>]*(?:token|sig|signature|qr|code|key|secret|expires)[^\s"'<>]*)`)
	privatePathPattern = regexp.MustCompile(`(?i)(/api/v1/events/[^/\s]+/materials/[^/\s]+/file)(?:\?[^\s"'<>]*)?`)
	phonePattern       = regexp.MustCompile(`(?:\+\d{1,3}[\s.\-]?|\b0)(?:\(?\d{2,4}\)?[\s.\-]?)?\d{3,4}[\s.\-]?\d{3,4}(?:[\s.\-]?\d{1,4})?\b`)
)

// RedactPII scrubs emails, phone numbers, ticket/QR tokens, bearer JWTs,
// and sensitive query strings/private URLs before writing strings to logs or errors.
func RedactPII(input string) string {
	if input == "" {
		return ""
	}

	out := privateURLPattern.ReplaceAllString(input, "$1?[redacted-url]")
	out = privatePathPattern.ReplaceAllString(out, "[redacted-private-url]")
	out = emailPattern.ReplaceAllString(out, "[redacted-email]")
	out = jwtPattern.ReplaceAllString(out, "[redacted-token]")
	out = bearerPattern.ReplaceAllString(out, "Bearer [redacted-token]")
	out = kvTokenPattern.ReplaceAllString(out, "$1$2[redacted-token]")
	out = phonePattern.ReplaceAllStringFunc(out, redactPhoneIfValid)
	return out
}

// RedactError returns a PII-redacted string representation of err, or "" when err is nil.
func RedactError(err error) string {
	if err == nil {
		return ""
	}
	return RedactPII(err.Error())
}

func redactPhoneIfValid(candidate string) string {
	digits := countDigits(candidate)
	if digits < 8 || digits > 15 {
		return candidate
	}
	if strings.Contains(candidate, "-") && looksLikeDate(candidate) {
		return candidate
	}
	return "[redacted-phone]"
}

func countDigits(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			n++
		}
	}
	return n
}

func looksLikeDate(s string) bool {
	if len(s) != 10 {
		return false
	}
	return s[4] == '-' && s[7] == '-'
}
