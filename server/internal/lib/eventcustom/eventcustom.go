package eventcustom

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	MaxCTATextLength          = 80
	MaxExtraLinks             = 10
	MaxLinkLabelLength        = 80
	MaxLinkURLLength          = 1000
	MaxTicketHolderInfoLength = 2000
)

var (
	hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

	ErrInvalidThemeColor = errors.New("warna tema harus berupa kode hex 6 digit, misalnya #086451")
	ErrCTATextTooLong    = errors.New("teks tombol daftar maksimal 80 karakter")
	ErrTooManyLinks      = errors.New("tautan informasi tambahan maksimal 10 item")
	ErrInvalidLinkLabel  = errors.New("label tautan wajib diisi dan maksimal 80 karakter")
	ErrInvalidLinkURL    = errors.New("tautan harus berupa URL HTTPS yang valid")
	ErrLinkURLTooLong    = errors.New("URL tautan maksimal 1000 karakter")
	ErrTicketInfoTooLong = errors.New("informasi pemegang tiket maksimal 2000 karakter")
)

// NormalizeThemeColor trims raw and validates that it is empty or a #RRGGBB hex color.
func NormalizeThemeColor(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if !hexColorPattern.MatchString(trimmed) {
		return "", ErrInvalidThemeColor
	}
	return strings.ToLower(trimmed), nil
}

// NormalizeCTAText trims raw and enforces MaxCTATextLength runes.
func NormalizeCTAText(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > MaxCTATextLength {
		return "", ErrCTATextTooLong
	}
	return trimmed, nil
}

// NormalizeLinkLabel trims raw and validates that it is non-empty and within MaxLinkLabelLength runes.
func NormalizeLinkLabel(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > MaxLinkLabelLength {
		return "", ErrInvalidLinkLabel
	}
	return trimmed, nil
}

// NormalizeHTTPSURL trims raw and validates that it is an HTTPS URL with a host and no credentials.
func NormalizeHTTPSURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ErrInvalidLinkURL
	}
	if len(trimmed) > MaxLinkURLLength {
		return "", ErrLinkURLTooLong
	}
	u, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" || u.User != nil {
		return "", ErrInvalidLinkURL
	}
	return trimmed, nil
}

// NormalizeTicketHolderInfo trims raw and enforces MaxTicketHolderInfoLength runes.
func NormalizeTicketHolderInfo(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > MaxTicketHolderInfoLength {
		return "", ErrTicketInfoTooLong
	}
	return trimmed, nil
}
