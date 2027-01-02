// Package siteimage validates the organizer's logo and site icon, renders the
// square icons browsers need, and names the files that hold them.
package siteimage

import (
	"bytes"
	"image"
	_ "image/jpeg" // registers the JPEG decoder
	_ "image/png"  // registers the PNG decoder
	"net/http"
	"regexp"
	"strings"

	"eventin/internal/lib/apperr"
)

const (
	// MaxBytes keeps a base64 copy inside the 4 MiB request body limit, so the
	// same file fits an MCP tool call.
	MaxBytes = 2 * 1024 * 1024
	// MaxSide bounds the memory needed to decode one image.
	MaxSide = 3000
	MinSide = 32

	// URLPrefix is where the API serves site images.
	URLPrefix = "/api/v1/media/site/"
)

const uuidPattern = `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`

var (
	originalPattern = regexp.MustCompile(`^` + uuidPattern + `\.(jpg|png|webp)$`)
	servedPattern   = regexp.MustCompile(`^` + uuidPattern + `(\.(jpg|png|webp)|-(192|512)\.png)$`)
)

// Image is an accepted upload.
type Image struct {
	Ext     string
	decoded image.Image // nil for WebP, which the standard library cannot decode
}

// Parse accepts a PNG, JPEG or WebP by content, never by name. PNG and JPEG are
// decoded in full, so a valid header on a broken or fake body is rejected.
func Parse(raw []byte) (Image, error) {
	if len(raw) == 0 {
		return Image{}, apperr.New(apperr.KindBadRequest, "File gambar kosong.")
	}
	if len(raw) > MaxBytes {
		return Image{}, ErrTooLarge()
	}
	switch http.DetectContentType(raw) {
	case "image/png":
		return decode(raw, ".png")
	case "image/jpeg":
		return decode(raw, ".jpg")
	case "image/webp":
		width, height, ok := webpSize(raw)
		if !ok {
			return Image{}, errBroken()
		}
		return Image{Ext: ".webp"}, checkSides(width, height)
	default:
		return Image{}, apperr.New(apperr.KindBadRequest, "Format gambar tidak didukung. Gunakan PNG, JPG, atau WebP.")
	}
}

// ErrTooLarge is the answer for a file above MaxBytes.
func ErrTooLarge() error {
	return apperr.New(apperr.KindBadRequest, "Ukuran gambar maksimal 2 MB.")
}

func errBroken() error {
	return apperr.New(apperr.KindBadRequest, "File gambar rusak atau isinya tidak sesuai formatnya.")
}

func decode(raw []byte, ext string) (Image, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return Image{}, errBroken()
	}
	// Check the declared size first: decoding allocates for every pixel.
	if err := checkSides(cfg.Width, cfg.Height); err != nil {
		return Image{}, err
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return Image{}, errBroken()
	}
	return Image{Ext: ext, decoded: img}, nil
}

func checkSides(width, height int) error {
	if min(width, height) < MinSide || max(width, height) > MaxSide {
		return apperr.New(apperr.KindBadRequest, "Lebar dan tinggi gambar harus %d–%d piksel.", MinSide, MaxSide)
	}
	return nil
}

// IsServable reports whether filename is one this package produced, so a
// request can never point outside the image directory.
func IsServable(filename string) bool {
	return servedPattern.MatchString(filename)
}

// URL returns the site-relative URL of a stored image, or "" when there is none.
func URL(filename string) string {
	if !originalPattern.MatchString(filename) {
		return ""
	}
	return URLPrefix + filename
}

// IconFile names the rendered square icon of a stored image. WebP has none, so
// browsers get the original.
func IconFile(filename string, side string) string {
	base, isWebP := strings.CutSuffix(filename, ".webp")
	if isWebP {
		return filename
	}
	return base[:strings.LastIndexByte(base, '.')] + "-" + side + ".png"
}

// Files lists every file stored for one upload: the original and its icons.
func Files(filename string) []string {
	if !originalPattern.MatchString(filename) {
		return nil
	}
	if strings.HasSuffix(filename, ".webp") {
		return []string{filename}
	}
	return []string{filename, IconFile(filename, IconSmall), IconFile(filename, IconLarge)}
}
