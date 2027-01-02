package siteimage

import (
	"encoding/binary"
	"hash/crc32"
	"image/color"
	"slices"
	"strings"
	"testing"
)

// withPNGSize rewrites the declared size, as a decompression bomb would.
func withPNGSize(raw []byte, width, height uint32) []byte {
	out := slices.Clone(raw)
	binary.BigEndian.PutUint32(out[16:], width)
	binary.BigEndian.PutUint32(out[20:], height)
	binary.BigEndian.PutUint32(out[29:], crc32.ChecksumIEEE(out[12:29]))
	return out
}

func webpFile(chunks ...[]byte) []byte {
	body := slices.Concat(chunks...)
	head := binary.LittleEndian.AppendUint32([]byte("RIFF"), uint32(len(body)+4))
	return slices.Concat(head, []byte("WEBP"), body)
}

func webpChunk(kind string, body ...byte) []byte {
	chunk := append(binary.LittleEndian.AppendUint32([]byte(kind), uint32(len(body))), body...)
	return append(chunk, make([]byte, len(body)%2)...)
}

func TestCheckPoster(t *testing.T) {
	poster := solid(80, 100, color.White)
	pngRaw, jpegRaw := pngBytes(t, poster), jpegBytes(t, poster)
	lossy := webpChunk("VP8 ", 0, 0, 0, 0x9d, 0x01, 0x2a, 80, 0, 100, 0, 0)
	lossless := webpChunk("VP8L", 0x2f, 79, 0xc0, 0x18, 0, 0, 0, 0, 0, 0)
	canvas := func(width, height uint32) []byte { return webpHeader(width, height)[12:] }

	for _, tc := range []struct {
		name    string
		raw     []byte
		wantErr string
	}{
		{"png", pngRaw, ""},
		{"jpeg", jpegRaw, ""},
		{"lossy webp", webpFile(lossy), ""},
		{"lossless webp", webpFile(lossless), ""},
		{"extended webp", webpFile(canvas(80, 100), lossy), ""},
		{"phone photo size", withPNGSize(pngRaw, 4000, 6000), ""},
		{"png bomb", withPNGSize(pngRaw, 50000, 50000), "terlalu besar"},
		{"png area", withPNGSize(pngRaw, 7000, 7000), "terlalu besar"},
		{"webp bomb", webpFile(canvas(16000000, 16000000), lossy), "terlalu besar"},
		{"endless jpeg scans", progressiveJPEG(800, 400, maxJPEGScans+1), "terlalu rumit"},
		{"cut png", pngRaw[:len(pngRaw)-12], "rusak"},
		{"cut jpeg", jpegRaw[:len(jpegRaw)-2], "rusak"},
		{"cut webp", webpFile(lossy)[:28], "rusak"},
		{"webp without a picture", webpFile(canvas(80, 100)), "rusak"},
		{"webp name only", []byte("RIFF\x04\x00\x00\x00WEBPVP"), "rusak"},
		{"png signature only", pngRaw[:16], "rusak"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckPoster(tc.raw)
			if tc.wantErr == "" && err != nil {
				t.Fatal(err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}
