package mapsurl

import (
	"errors"
	"net/url"
	"strings"
)

const MaxURLLength = 1000

// ErrInvalid is returned when a URL is not a safe Google Maps HTTPS link.
var ErrInvalid = errors.New("tautan harus berupa URL HTTPS Google Maps yang valid")

// ErrTooLong is returned when a URL exceeds MaxURLLength.
var ErrTooLong = errors.New("tautan Google Maps maksimal 1000 karakter")

var mapsOnlyHosts = map[string]bool{
	"maps.google.com":   true,
	"maps.google.co.id": true,
	"maps.app.goo.gl":   true,
}

var pathScopedHosts = map[string]bool{
	"goo.gl":           true,
	"google.com":       true,
	"www.google.com":   true,
	"google.co.id":     true,
	"www.google.co.id": true,
}

// Normalize trims raw and validates that it is either empty or an HTTPS link
// pointing to an official Google Maps host without embedded credentials.
func Normalize(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if len(trimmed) > MaxURLLength {
		return "", ErrTooLong
	}

	u, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.User != nil {
		return "", ErrInvalid
	}
	if u.Port() != "" {
		return "", ErrInvalid
	}

	host := strings.ToLower(u.Hostname())
	if !isAllowedHostAndPath(host, u.Path) {
		return "", ErrInvalid
	}
	return trimmed, nil
}

func isAllowedHostAndPath(host, path string) bool {
	if mapsOnlyHosts[host] {
		return true
	}
	if !pathScopedHosts[host] {
		return false
	}
	return path == "/maps" || strings.HasPrefix(path, "/maps/")
}
