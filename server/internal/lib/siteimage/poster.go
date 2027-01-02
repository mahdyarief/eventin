package siteimage

import (
	"bytes"
	"encoding/binary"
	"image"
	"net/http"

	"eventin/internal/lib/apperr"
)

// Poster bounds. The server stores a poster without decoding its pixels, so
// these protect the browsers that open it.
const (
	maxPosterSide   = 8000
	maxPosterPixels = 40_000_000
)

// CheckPoster inspects a JPEG, PNG or WebP event poster from its header and
// structure alone: no pixel is ever allocated, so a small file cannot make the
// server expand it.
func CheckPoster(raw []byte) error {
	if http.DetectContentType(raw) == "image/webp" {
		return checkPosterSize(webpSize(raw))
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return errBroken()
	}
	// A file cut short keeps its header but loses its end.
	end := map[string][]byte{"png": []byte("IEND\xaeB`\x82"), "jpeg": {0xff, 0xd9}}[format]
	if !bytes.Contains(raw[len(raw)/2:], end) {
		return errBroken()
	}
	if err := checkPosterSize(cfg.Width, cfg.Height); err != nil {
		return err
	}
	return checkScans(raw, format)
}

func checkPosterSize(width, height int) error {
	if width < 1 || height < 1 {
		return errBroken()
	}
	if max(width, height) > maxPosterSide || width*height > maxPosterPixels {
		return apperr.New(apperr.KindBadRequest, "Gambar terlalu besar. Sisi maksimal %d piksel dan luas maksimal %d megapiksel.", maxPosterSide, maxPosterPixels/1_000_000)
	}
	return nil
}

// webpSize walks the chunks of a WebP (RFC 9649), because the standard library
// has no WebP decoder. It returns the largest declared size, or 0, 0 when the
// file is cut short or holds no picture.
func webpSize(raw []byte) (width, height int) {
	hasPicture := false
	for rest := raw[12:]; len(rest) >= 8; {
		kind, length := string(rest[:4]), uint64(binary.LittleEndian.Uint32(rest[4:]))
		if length > uint64(len(rest)-8) {
			return 0, 0
		}
		w, h := webpChunkSize(kind, rest[8:8+length])
		width, height = max(width, w), max(height, h)
		hasPicture = hasPicture || (kind != "VP8X" && w > 0)
		next := 8 + length + length%2 // chunks are padded to even sizes
		rest = rest[min(next, uint64(len(rest))):]
	}
	if !hasPicture {
		return 0, 0
	}
	return width, height
}

// webpChunkSize returns the size a chunk declares, or 0, 0 when it declares none.
func webpChunkSize(kind string, body []byte) (width, height int) {
	if len(body) < 10 {
		return 0, 0
	}
	switch {
	case kind == "VP8X":
		return uint24(body[4:]) + 1, uint24(body[7:]) + 1
	case kind == "ANMF" && len(body) > 16:
		return uint24(body[6:]) + 1, uint24(body[9:]) + 1
	case kind == "VP8L" && body[0] == 0x2f:
		bits := binary.LittleEndian.Uint32(body[1:])
		return int(bits&0x3fff) + 1, int(bits>>14&0x3fff) + 1
	case kind == "VP8 " && bytes.Equal(body[3:6], []byte{0x9d, 0x01, 0x2a}):
		return int(binary.LittleEndian.Uint16(body[6:]) & 0x3fff), int(binary.LittleEndian.Uint16(body[8:]) & 0x3fff)
	default:
		return 0, 0
	}
}

func uint24(b []byte) int {
	return int(b[0]) | int(b[1])<<8 | int(b[2])<<16
}
