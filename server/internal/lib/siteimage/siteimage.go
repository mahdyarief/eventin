// Package siteimage validates the organizer's logo and site icon, renders the
// square icons browsers need, and names the files that hold them.
package siteimage

import (
	"context"
	"image"
	"net/http"
	"regexp"
	"strings"

	"eventin/internal/lib/apperr"
)

const (
	// MaxBytes keeps a base64 copy inside the 4 MiB request body limit, so the
	// same file fits an MCP tool call.
	MaxBytes = 2 * 1024 * 1024
	// MaxSide bounds the pixels, and so the memory, of one decoded image.
	MaxSide = 3000
	MinSide = 32

	// URLPrefix is where the API serves site images.
	URLPrefix = "/api/v1/media/site/"
	// CurrentLogo is the name that always answers with the logo in use, for
	// emails that outlive an upload.
	CurrentLogo    = "logo"
	CurrentLogoURL = URLPrefix + CurrentLogo
)

// limits are the shape rules of one kind of image; MaxSide applies to all.
type limits struct{ minSide, maxRatio int }

// The ratio keeps a logo readable at the height of the site header.
var logoLimits = limits{minSide: MinSide, maxRatio: 10}

const uuidPattern = `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`

var (
	originalPattern = regexp.MustCompile(`^` + uuidPattern + `\.(jpg|png)$`)
	servedPattern   = regexp.MustCompile(`^` + uuidPattern + `(\.(jpg|png)|-(192|512)\.png)$`)
)

var extensions = map[string]string{"image/png": ".png", "image/jpeg": ".jpg"}

// Image is an accepted upload: the file to store and, for a logo or icon, its
// square icons by side.
type Image struct {
	Ext     string
	Content []byte
	Icons   map[string][]byte
}

// Process accepts a logo or icon and renders its square icons. The upload is
// stored as it was sent.
func Process(ctx context.Context, raw []byte) (Image, error) {
	return process(ctx, raw, logoLimits, func(decoded image.Image, ext string) (Image, error) {
		icons, err := renderIcons(decoded)
		return Image{Ext: ext, Content: raw, Icons: icons}, err
	})
}

// process accepts a PNG or JPEG by content, never by name, and renders it.
// The image is decoded in full, so a valid header on a broken or fake
// body is rejected. WebP is refused because the standard library cannot decode
// it, which leaves no proof that the file shows anything. It gives up when ctx
// ends, also while waiting for another image to finish.
func process(ctx context.Context, raw []byte, shape limits, render func(decoded image.Image, ext string) (Image, error)) (Image, error) {
	if len(raw) == 0 {
		return Image{}, apperr.New(apperr.KindBadRequest, "File gambar kosong.")
	}
	if len(raw) > MaxBytes {
		return Image{}, ErrTooLarge()
	}
	ext, ok := extensions[http.DetectContentType(raw)]
	if !ok {
		return Image{}, apperr.New(apperr.KindBadRequest, "Format gambar tidak didukung. Gunakan PNG atau JPG.")
	}
	if err := checkDecodeCost(raw, shape); err != nil {
		return Image{}, err
	}
	release, err := acquireDecodeSlot(ctx)
	if err != nil {
		return Image{}, err
	}
	defer release()
	decoded, err := decode(ctx, raw)
	if err != nil {
		return Image{}, err
	}
	return render(decoded, ext)
}

// ErrTooLarge is the answer for a file above MaxBytes.
func ErrTooLarge() error {
	return apperr.New(apperr.KindBadRequest, "Ukuran gambar maksimal 2 MB.")
}

func errBroken() error {
	return apperr.New(apperr.KindBadRequest, "File gambar rusak atau isinya tidak sesuai formatnya.")
}

func errBusy() error {
	return apperr.New(apperr.KindTooManyRequests, "Server sedang memproses gambar lain. Coba unggah lagi sebentar lagi.")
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

// IconFile names the rendered square icon of a stored image.
func IconFile(filename string, side string) string {
	return filename[:strings.LastIndexByte(filename, '.')] + "-" + side + ".png"
}

// Files lists every file stored for one upload: the original and its icons.
func Files(filename string) []string {
	if !originalPattern.MatchString(filename) {
		return nil
	}
	return []string{filename, IconFile(filename, IconSmall), IconFile(filename, IconLarge)}
}
