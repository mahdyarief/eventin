package siteimage

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
)

// Icon sides: the small one serves tabs and the iOS home screen, both serve
// the web app manifest.
const (
	IconSmall = "192"
	IconLarge = "512"
)

// RenderIcons returns the square PNG icons of an upload keyed by side. The
// image is fitted on white, because iOS paints transparency black and a dark
// logo would vanish on a dark tab bar. WebP has no icons.
func (i Image) RenderIcons() (map[string][]byte, error) {
	if i.decoded == nil {
		return nil, nil
	}
	icons := make(map[string][]byte, 2)
	for side, pixels := range map[string]int{IconSmall: 192, IconLarge: 512} {
		raw, err := renderSquare(i.decoded, pixels)
		if err != nil {
			return nil, err
		}
		icons[side] = raw
	}
	return icons, nil
}

func renderSquare(src image.Image, side int) ([]byte, error) {
	b := src.Bounds()
	longest := max(b.Dx(), b.Dy())
	width, height := max(1, b.Dx()*side/longest), max(1, b.Dy()*side/longest)
	left, top := (side-width)/2, (side-height)/2

	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	for y := range height {
		y0 := b.Min.Y + y*b.Dy()/height
		y1 := max(y0+1, b.Min.Y+(y+1)*b.Dy()/height)
		for x := range width {
			x0 := b.Min.X + x*b.Dx()/width
			x1 := max(x0+1, b.Min.X+(x+1)*b.Dx()/width)
			dst.SetRGBA(left+x, top+y, averageOnWhite(src, image.Rect(x0, y0, x1, y1)))
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// averageOnWhite blends one source area into a single opaque pixel.
func averageOnWhite(src image.Image, area image.Rectangle) color.RGBA {
	var red, green, blue, count uint64
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			r, g, b, a := src.At(x, y).RGBA() // premultiplied, 16 bits per channel
			white := uint64(0xffff - a)
			red += uint64(r) + white
			green += uint64(g) + white
			blue += uint64(b) + white
			count++
		}
	}
	channel := func(sum uint64) uint8 { return uint8(sum / count >> 8) }
	return color.RGBA{R: channel(red), G: channel(green), B: channel(blue), A: 0xff}
}
