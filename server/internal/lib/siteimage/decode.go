package siteimage

import (
	"bytes"
	"context"
	"image"
	_ "image/jpeg" // registers the JPEG decoder
	_ "image/png"  // registers the PNG decoder
	"io"

	"eventin/internal/lib/apperr"
)

// maxJPEGScans bounds decode time. A progressive JPEG may repeat empty scans
// that cost a few hundred bytes each yet revisit every pixel; encoders write
// around ten.
const maxJPEGScans = 50

// decodeSlot admits one image at a time, because a decoded image takes up to
// 100 times the memory of its file.
var decodeSlot = make(chan struct{}, 1)

func acquireDecodeSlot(ctx context.Context) (release func(), err error) {
	select {
	case decodeSlot <- struct{}{}:
		return func() { <-decodeSlot }, nil
	case <-ctx.Done():
		return nil, errBusy()
	}
}

// contextReader fails once ctx is done, which stops a decode that is running.
type contextReader struct {
	ctx context.Context
	src io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.src.Read(p)
}

func decode(ctx context.Context, raw []byte) (image.Image, error) {
	img, _, err := image.Decode(contextReader{ctx: ctx, src: bytes.NewReader(raw)})
	if ctx.Err() != nil {
		return nil, errBusy()
	}
	if err != nil {
		return nil, errBroken()
	}
	return img, nil
}

// checkDecodeCost rejects an image from its header and markers alone, before
// anything is allocated for its pixels.
func checkDecodeCost(raw []byte, shape limits) error {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return errBroken()
	}
	if err := shape.check(cfg.Width, cfg.Height); err != nil {
		return err
	}
	return checkScans(raw, format)
}

func checkScans(raw []byte, format string) error {
	// Compressed data escapes 0xFF, so this never counts fewer scans than there are.
	if format == "jpeg" && bytes.Count(raw, []byte{0xff, 0xda}) > maxJPEGScans {
		return apperr.New(apperr.KindBadRequest, "Gambar JPG ini terlalu rumit untuk diproses. Simpan ulang sebagai PNG atau JPG biasa.")
	}
	return nil
}

func (l limits) check(width, height int) error {
	short, long := min(width, height), max(width, height)
	if short < l.minSide || long > MaxSide {
		return apperr.New(apperr.KindBadRequest, "Lebar dan tinggi gambar harus %d–%d piksel.", l.minSide, MaxSide)
	}
	if long > short*l.maxRatio {
		return apperr.New(apperr.KindBadRequest, "Gambar terlalu panjang. Sisi panjang maksimal %d kali sisi pendek.", l.maxRatio)
	}
	return nil
}
