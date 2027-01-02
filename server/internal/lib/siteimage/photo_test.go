package siteimage

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"slices"
	"strings"
	"testing"
)

// withEXIF inserts an orientation and a marker text, as a camera would.
func withEXIF(raw []byte, orientation byte, secret string) []byte {
	body := []byte("Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00")
	body = append(append(body, orientation, 0, 0, 0, 0, 0, 0, 0), secret...)
	return slices.Concat(raw[:2], jpegSegment(0xe1, body...), raw[2:])
}

func TestProcessPhoto(t *testing.T) {
	for _, tc := range []struct {
		name          string
		raw           []byte
		width, height int
		wantErr       string
	}{
		{"wide photo is scaled down", jpegBytes(t, solid(3000, 1500, color.White)), 1600, 800, ""},
		{"small photo is not enlarged", pngBytes(t, solid(800, 400, color.White)), 800, 400, ""},
		{"too small", pngBytes(t, solid(800, 399, color.White)), 0, 0, "400–3000 piksel"},
		{"strip", pngBytes(t, solid(1700, 400, color.White)), 0, 0, "4 kali"},
		{"endless scans", progressiveJPEG(800, 400, maxJPEGScans+1), 0, 0, "terlalu rumit"},
		{"webp", webpHeader(800, 400), 0, 0, "Gunakan PNG atau JPG"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			photo, err := ProcessPhoto(t.Context(), tc.raw)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := jpeg.DecodeConfig(bytes.NewReader(photo.Content))
			if err != nil || photo.Ext != ".jpg" || cfg.Width != tc.width || cfg.Height != tc.height {
				t.Fatalf("%s %dx%d, %v", photo.Ext, cfg.Width, cfg.Height, err)
			}
		})
	}
}

func TestProcessPhotoDropsMetadataAndKeepsTheOrientation(t *testing.T) {
	const secret = "GPS -6.2, 106.8"
	src := solid(800, 400, color.White).(*image.NRGBA)
	for y := range 400 {
		for x := range 100 {
			src.Set(x, y, color.Black) // the left edge
		}
	}
	photo, err := ProcessPhoto(t.Context(), withEXIF(jpegBytes(t, src), 6, secret))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(photo.Content, []byte("GPS")) || bytes.Contains(photo.Content, []byte("Exif")) {
		t.Error("metadata survived")
	}
	out, err := jpeg.Decode(bytes.NewReader(photo.Content))
	if err != nil {
		t.Fatal(err)
	}
	if out.Bounds().Size() != image.Pt(400, 800) {
		t.Fatalf("size = %v, want it turned upright", out.Bounds().Size())
	}
	// A quarter turn clockwise moves the left edge to the top.
	top, _, _, _ := out.At(200, 20).RGBA()
	bottom, _, _, _ := out.At(200, 780).RGBA()
	if top > 0x2000 || bottom < 0xe000 {
		t.Errorf("top %x bottom %x, want black above white", top, bottom)
	}
}

func TestOrientMovesTheTopLeftCorner(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 2))
	src.SetRGBA(0, 0, color.RGBA{R: 0xff, A: 0xff})
	for orientation, want := range map[int]image.Point{
		0: {0, 0}, 1: {0, 0}, 2: {2, 0}, 3: {2, 1}, 4: {0, 1}, 5: {0, 0}, 6: {1, 0}, 7: {1, 2}, 8: {0, 2}, 99: {0, 0},
	} {
		if got := orient(src, orientation); got.RGBAAt(want.X, want.Y).R != 0xff {
			t.Errorf("orientation %d: corner is not at %v", orientation, want)
		}
	}
}

func TestExifOrientationSurvivesHostileFiles(t *testing.T) {
	valid := withEXIF([]byte{0xff, 0xd8, 0xff, 0xda, 0, 2}, 6, "")
	if got := exifOrientation(valid); got != 6 {
		t.Fatalf("orientation = %d, want 6", got)
	}
	if got := exifOrientation(slices.Insert(slices.Clone(valid), 2, 0xff, 0xff)); got != 6 {
		t.Fatalf("orientation after padding = %d, want 6", got)
	}
	for cut := range len(valid) {
		exifOrientation(valid[:cut])
		for _, value := range []byte{0, 0x7f, 0xff} {
			broken := slices.Clone(valid)
			broken[cut] = value
			exifOrientation(broken)
		}
	}
}
