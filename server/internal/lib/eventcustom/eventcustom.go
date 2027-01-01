package eventcustom

import (
	"errors"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	MaxCTATextLength          = 80
	MaxExtraLinks             = 10
	MaxLinkLabelLength        = 80
	MaxLinkURLLength          = 1000
	MaxTicketHolderInfoLength = 2000

	// Buttons in the theme color carry white text, so WCAG AA (4.5:1) decides which colors are usable.
	minThemeContrast = 4.5
)

var (
	hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

	ErrInvalidThemeColor  = errors.New("warna tema harus berupa kode hex 6 digit, misalnya #086451")
	ErrThemeColorTooLight = errors.New("warna tema terlalu terang, sehingga teks putih pada tombol sulit dibaca. Pilih warna yang lebih gelap")
	ErrCTATextTooLong     = errors.New("teks tombol daftar maksimal 80 karakter")
	ErrTooManyLinks       = errors.New("tautan informasi tambahan maksimal 10 item")
	ErrInvalidLinkLabel   = errors.New("label tautan wajib diisi dan maksimal 80 karakter")
	ErrInvalidLinkURL     = errors.New("tautan harus berupa URL HTTPS yang valid")
	ErrLinkURLTooLong     = errors.New("URL tautan maksimal 1000 karakter")
	ErrTicketInfoTooLong  = errors.New("informasi pemegang tiket maksimal 2000 karakter")
)

// NormalizeThemeColor trims raw and validates that it is empty or a #RRGGBB hex color
// on which white text stays readable.
func NormalizeThemeColor(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if !hexColorPattern.MatchString(trimmed) {
		return "", ErrInvalidThemeColor
	}
	if contrastWithWhite(trimmed) < minThemeContrast {
		return "", ErrThemeColorTooLight
	}
	return strings.ToLower(trimmed), nil
}

// UsableThemeColor returns the normalized color, or empty (the default color) when the current
// rules reject it. Copies of older events use it so the copy itself stays valid.
func UsableThemeColor(saved string) string {
	color, err := NormalizeThemeColor(saved)
	if err != nil {
		return ""
	}
	return color
}

// contrastWithWhite returns the WCAG contrast ratio between white and a valid #RRGGBB color.
func contrastWithWhite(hex string) float64 {
	const white = 1.0
	luminance := 0.2126*linearChannel(hex[1:3]) + 0.7152*linearChannel(hex[3:5]) + 0.0722*linearChannel(hex[5:7])
	return (white + 0.05) / (luminance + 0.05)
}

func linearChannel(hexPair string) float64 {
	value, _ := strconv.ParseUint(hexPair, 16, 8) // hexColorPattern already accepted the digits
	channel := float64(value) / 255
	if channel <= 0.04045 {
		return channel / 12.92
	}
	return math.Pow((channel+0.055)/1.055, 2.4)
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
