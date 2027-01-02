package siteimage

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"slices"
	"strings"
	"testing"
)

const testFile = "123e4567-e89b-12d3-a456-426614174000"

func solid(width, height int, c color.Color) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.Set(x, y, c)
		}
	}
	return img
}

func pngBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func jpegBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// webpBytes builds a container with one frame header, which is all webpSize reads.
func webpBytes(chunk string, frame []byte) []byte {
	raw := append([]byte("RIFF\x00\x00\x00\x00WEBP"+chunk+"\x00\x00\x00\x00"), frame...)
	raw = append(raw, make([]byte, 16)...)
	binary.LittleEndian.PutUint32(raw[4:], uint32(len(raw)-8))
	return raw
}

func vp8x(width, height int) []byte {
	w, h := width-1, height-1
	return webpBytes("VP8X", []byte{0, 0, 0, 0, byte(w), byte(w >> 8), byte(w >> 16), byte(h), byte(h >> 8), byte(h >> 16)})
}

func TestParse(t *testing.T) {
	purple := color.NRGBA{R: 0x6b, G: 0x2d, B: 0x7b, A: 0xff}
	validPNG := pngBytes(t, solid(64, 40, purple))
	lossless := uint32(63) | uint32(39)<<14
	for _, tc := range []struct {
		name    string
		raw     []byte
		wantExt string
		wantErr string
	}{
		{"png", validPNG, ".png", ""},
		{"jpeg", jpegBytes(t, solid(64, 40, purple)), ".jpg", ""},
		{"webp extended", vp8x(64, 40), ".webp", ""},
		{"webp lossy", webpBytes("VP8 ", []byte{0, 0, 0, 0x9d, 0x01, 0x2a, 64, 0, 40, 0}), ".webp", ""},
		{"webp lossless", webpBytes("VP8L", binary.LittleEndian.AppendUint32([]byte{0x2f}, lossless)), ".webp", ""},
		{"empty", nil, "", "kosong"},
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), "", "tidak didukung"},
		{"svg with xml prolog", []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"/>`), "", "tidak didukung"},
		{"gif", []byte("GIF89a\x40\x00\x40\x00\x00\x00\x00"), "", "tidak didukung"},
		{"html", []byte("<html><body>hi</body></html>"), "", "tidak didukung"},
		{"png signature on a fake body", append([]byte("\x89PNG\r\n\x1a\n"), "<script>alert(1)</script>"...), "", "rusak"},
		{"truncated png", validPNG[:len(validPNG)-20], "", "rusak"},
		{"jpeg signature on a fake body", append([]byte{0xff, 0xd8, 0xff, 0xe0}, "<script>"...), "", "rusak"},
		{"webp without a frame", webpBytes("JUNK", []byte{1, 2, 3}), "", "tidak didukung"},
		{"truncated webp", vp8x(64, 40)[:31], "", "rusak"},
		{"too large", append(slices.Clone(validPNG), make([]byte, MaxBytes)...), "", "maksimal 2 MB"},
		{"too small", pngBytes(t, solid(64, MinSide-1, purple)), "", "piksel"},
		{"too wide", pngBytes(t, solid(MaxSide+1, 40, purple)), "", "piksel"},
		{"webp too wide", vp8x(MaxSide+1, 40), "", "piksel"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img, err := Parse(tc.raw)
			if tc.wantErr == "" {
				if err != nil || img.Ext != tc.wantExt {
					t.Fatalf("Parse() = %q, %v, want %q", img.Ext, err, tc.wantExt)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Parse() err = %v, want it to mention %q", err, tc.wantErr)
			}
		})
	}
}

func TestRenderIconsFitsTheImageOnWhite(t *testing.T) {
	img, err := Parse(pngBytes(t, solid(400, 100, color.NRGBA{R: 0xff, A: 0x80})))
	if err != nil {
		t.Fatal(err)
	}
	icons, err := img.RenderIcons()
	if err != nil {
		t.Fatal(err)
	}
	for side, pixels := range map[string]int{IconSmall: 192, IconLarge: 512} {
		icon, err := png.Decode(bytes.NewReader(icons[side]))
		if err != nil {
			t.Fatalf("decode %s: %v", side, err)
		}
		if icon.Bounds() != image.Rect(0, 0, pixels, pixels) {
			t.Fatalf("icon %s bounds = %v", side, icon.Bounds())
		}
		if got := color.NRGBAModel.Convert(icon.At(pixels/2, 2)); got != (color.NRGBA{0xff, 0xff, 0xff, 0xff}) {
			t.Errorf("icon %s margin = %v, want white", side, got)
		}
		centre := color.NRGBAModel.Convert(icon.At(pixels/2, pixels/2)).(color.NRGBA)
		if centre.R != 0xff || centre.G != 0x7f || centre.A != 0xff {
			t.Errorf("icon %s centre = %v, want half-transparent red on white", side, centre)
		}
	}
}

func TestFileNames(t *testing.T) {
	if got := URL(testFile + ".png"); got != URLPrefix+testFile+".png" {
		t.Errorf("URL() = %q", got)
	}
	for _, name := range []string{"", "logo.png", "../" + testFile + ".png", testFile + ".svg", testFile + "-192.png"} {
		if URL(name) != "" || Files(name) != nil {
			t.Errorf("%q must not be accepted as a stored image", name)
		}
	}
	if got, want := Files(testFile+".jpg"), []string{testFile + ".jpg", testFile + "-192.png", testFile + "-512.png"}; !slices.Equal(got, want) {
		t.Errorf("Files(jpg) = %v, want %v", got, want)
	}
	if got := Files(testFile + ".webp"); !slices.Equal(got, []string{testFile + ".webp"}) {
		t.Errorf("Files(webp) = %v", got)
	}
	for name, want := range map[string]bool{
		testFile + ".png": true, testFile + "-512.png": true, testFile + "-64.png": false,
		testFile + ".svg": false, "../" + testFile + ".png": false, testFile + ".png/..": false,
	} {
		if IsServable(name) != want {
			t.Errorf("IsServable(%q) = %v, want %v", name, !want, want)
		}
	}
}
