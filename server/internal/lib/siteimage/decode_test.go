package siteimage

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image/color"
	"strings"
	"testing"
	"time"

	"eventin/internal/lib/apperr"
)

// webpHeader is a 30-byte extended WebP that declares a canvas and holds no image.
func webpHeader(width, height uint32) []byte {
	raw := []byte("RIFF\x16\x00\x00\x00WEBPVP8X\x0a\x00\x00\x00\x00\x00\x00\x00")
	for _, side := range []uint32{width, height} {
		raw = append(raw, binary.LittleEndian.AppendUint32(nil, side-1)[:3]...)
	}
	return raw
}

func jpegSegment(marker byte, body ...byte) []byte {
	head := binary.BigEndian.AppendUint16([]byte{0xff, marker}, uint16(len(body)+2))
	return append(head, body...)
}

// progressiveJPEG builds a valid gray image whose scans after the first carry
// no data but still make the decoder visit every block.
func progressiveJPEG(width, height uint16, scans int) []byte {
	blocks := (int(width) + 7) / 8 * ((int(height) + 7) / 8)
	frame := binary.BigEndian.AppendUint16([]byte{8}, height)
	frame = append(binary.BigEndian.AppendUint16(frame, width), 1, 1, 0x11, 0)
	oneCode := append([]byte{1}, make([]byte, 15)...) // one Huffman code, of one bit

	raw := []byte{0xff, 0xd8}
	raw = append(raw, jpegSegment(0xdb, append([]byte{0}, bytes.Repeat([]byte{1}, 64)...)...)...)
	raw = append(raw, jpegSegment(0xc2, frame...)...)
	raw = append(raw, jpegSegment(0xc4, append(append([]byte{0x00}, oneCode...), 0x00)...)...)
	raw = append(raw, jpegSegment(0xc4, append(append([]byte{0x10}, oneCode...), 0xe0)...)...)
	raw = append(raw, jpegSegment(0xda, 1, 1, 0, 0, 0, 0)...)
	raw = append(raw, make([]byte, blocks/8+1)...)
	for scan := 1; scan < scans; scan++ {
		approximation := byte(0x10)
		if scan == 1 {
			approximation = 0x01
		}
		raw = append(raw, jpegSegment(0xda, 1, 1, 0, 1, 63, approximation)...)
		// Each 15-bit run of zeros skips 16384 blocks.
		raw = append(raw, make([]byte, (blocks/16384+1)*15/8+1)...)
	}
	return append(raw, 0xff, 0xd9)
}

func assertBusy(t *testing.T, err error) {
	t.Helper()
	var appErr *apperr.Error
	if !errors.As(err, &appErr) || appErr.Kind != apperr.KindTooManyRequests {
		t.Fatalf("err = %v, want the busy answer", err)
	}
}

func TestProcessWaitsForTheRunningDecode(t *testing.T) {
	raw := pngBytes(t, solid(64, 40, color.White))
	release, err := acquireDecodeSlot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	_, err = Process(ctx, raw)
	release()
	assertBusy(t, err)

	if _, err := Process(t.Context(), raw); err != nil {
		t.Fatalf("after the slot was released: %v", err)
	}
	if _, err := Process(t.Context(), raw); err != nil {
		t.Fatalf("Process() kept the slot: %v", err)
	}
}

// countdownContext ends after a number of checks, so the decode is already
// running when it does.
type countdownContext struct {
	context.Context
	checks int
}

func (c *countdownContext) Err() error {
	c.checks--
	if c.checks < 0 {
		return context.Canceled
	}
	return nil
}

func TestDecodeStopsWhenTheContextEnds(t *testing.T) {
	raw := progressiveJPEG(1024, 1024, 2000)
	reads := len(raw) / 4096
	ctx := &countdownContext{Context: t.Context(), checks: 2}
	_, err := decode(ctx, raw)
	assertBusy(t, err)
	if seen := 2 - ctx.checks; seen >= reads {
		t.Fatalf("decode read on after the context ended: %d checks for %d reads", seen, reads)
	}
}

func TestMaximumScansDecodeQuickly(t *testing.T) {
	start := time.Now()
	if _, err := Process(t.Context(), progressiveJPEG(MaxSide, MaxSide, maxJPEGScans)); err != nil {
		t.Fatal(err)
	}
	// Generous for a slow CI machine: unbounded scans take minutes.
	if took := time.Since(start); took > 10*time.Second {
		t.Fatalf("costliest accepted JPEG took %v", took)
	}
	if _, err := Process(t.Context(), progressiveJPEG(MaxSide, MaxSide, 500)); err == nil || !strings.Contains(err.Error(), "terlalu rumit") {
		t.Fatalf("500 scans: err = %v", err)
	}
}
