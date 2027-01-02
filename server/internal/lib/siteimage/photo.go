package siteimage

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/jpeg"
)

const (
	// photoSide fits a half-screen picture and keeps the file small enough for
	// link previews.
	photoSide    = 1600
	photoQuality = 80
)

// Hero images fill wide areas, so small or strip-shaped files look broken.
var photoLimits = limits{minSide: 400, maxRatio: 4}

// ProcessPhoto accepts a hero image under the same rules as Process and
// re-encodes it as a JPEG of at most photoSide pixels. That drops its metadata,
// such as where a photo was taken.
func ProcessPhoto(ctx context.Context, raw []byte) (Image, error) {
	return process(ctx, raw, photoLimits, func(decoded image.Image, _ string) (Image, error) {
		size := decoded.Bounds().Size()
		longest := max(size.X, size.Y)
		side := min(longest, photoSide)
		scaled := scaleOnWhite(decoded, size.X*side/longest, size.Y*side/longest)

		var out bytes.Buffer
		err := jpeg.Encode(&out, orient(scaled, exifOrientation(raw)), &jpeg.Options{Quality: photoQuality})
		return Image{Ext: ".jpg", Content: out.Bytes()}, err
	})
}

// orient turns src the way its EXIF orientation (1 to 8) asks a viewer to.
func orient(src *image.RGBA, orientation int) *image.RGBA {
	width, height := src.Rect.Dx(), src.Rect.Dy()
	var from func(x, y int) (int, int)
	switch orientation {
	case 2:
		from = func(x, y int) (int, int) { return width - 1 - x, y }
	case 3:
		from = func(x, y int) (int, int) { return width - 1 - x, height - 1 - y }
	case 4:
		from = func(x, y int) (int, int) { return x, height - 1 - y }
	case 5:
		from = func(x, y int) (int, int) { return y, x }
	case 6:
		from = func(x, y int) (int, int) { return y, height - 1 - x }
	case 7:
		from = func(x, y int) (int, int) { return width - 1 - y, height - 1 - x }
	case 8:
		from = func(x, y int) (int, int) { return width - 1 - y, x }
	default:
		return src
	}
	size := image.Pt(width, height)
	if orientation >= 5 {
		size = image.Pt(height, width)
	}
	dst := image.NewRGBA(image.Rectangle{Max: size})
	for y := range size.Y {
		for x := range size.X {
			dst.SetRGBA(x, y, src.RGBAAt(from(x, y)))
		}
	}
	return dst
}

const (
	markerSOS  = 0xda
	markerAPP1 = 0xe1

	tagOrientation = 0x0112
)

// exifOrientation reads the orientation a camera stored in a JPEG, or 0.
func exifOrientation(raw []byte) int {
	if !bytes.HasPrefix(raw, []byte{0xff, 0xd8}) {
		return 0
	}
	rest := raw[2:]
	for len(rest) >= 4 && rest[0] == 0xff && rest[1] != markerSOS {
		if rest[1] == 0xff { // padding before a marker
			rest = rest[1:]
			continue
		}
		end := 2 + int(binary.BigEndian.Uint16(rest[2:]))
		if end < 4 || end > len(rest) {
			return 0
		}
		tiff, isExif := bytes.CutPrefix(rest[4:end], []byte("Exif\x00\x00"))
		if rest[1] == markerAPP1 && isExif {
			return tiffOrientation(tiff)
		}
		rest = rest[end:]
	}
	return 0
}

func tiffOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 0
	}
	var order binary.ByteOrder = binary.BigEndian
	if tiff[0] == 'I' {
		order = binary.LittleEndian
	}
	start := uint64(order.Uint32(tiff[4:]))
	if start+2 > uint64(len(tiff)) {
		return 0
	}
	entries := tiff[start+2:]
	for range order.Uint16(tiff[start:]) {
		if len(entries) < 12 {
			return 0
		}
		if order.Uint16(entries) == tagOrientation {
			return int(order.Uint16(entries[8:]))
		}
		entries = entries[12:]
	}
	return 0
}
