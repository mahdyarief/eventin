package ticketpdf

import (
	"bytes"
	"compress/zlib"
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

// arabicFont is the PDF resource name of the embedded font. Latin text keeps
// using the built-in fonts F1 to F3.
const arabicFont = "F4"

// See DejaVuSans-Arabic.LICENSE.txt; regenerate with scripts/subset-arabic-pdf-font.py.
//
//go:embed DejaVuSans-Arabic.ttf
var arabicFontFile []byte

var arabicFontStream = sync.OnceValue(func() []byte { return deflate(arabicFontFile) })

func deflate(data []byte) []byte {
	var out bytes.Buffer
	w := zlib.NewWriter(&out)
	// Writing to a bytes.Buffer cannot fail.
	_, _ = w.Write(data)
	_ = w.Close()
	return out.Bytes()
}

// arabicHex encodes runes as the two-byte glyph IDs expected by Identity-H.
func arabicHex(visual []rune) string {
	var b strings.Builder
	for _, r := range visual {
		if glyph, ok := arabicGlyphs[r]; ok {
			fmt.Fprintf(&b, "%04X", glyph.id)
		}
	}
	return b.String()
}

func arabicWidth(text string, size float64) float64 {
	units := 0
	for _, r := range shapeArabic(text) {
		units += arabicGlyphs[r].width
	}
	return float64(units) * size / 1000
}

// arabicFontObjects returns the five PDF objects of the embedded font, numbered
// from firstID; the first one is the font that pages refer to.
func arabicFontObjects(firstID int) []string {
	var widths, unicodeMap strings.Builder
	// A bfchar section may hold at most 100 entries.
	for chunk := range slices.Chunk(slices.Sorted(maps.Keys(arabicGlyphs)), 100) {
		fmt.Fprintf(&unicodeMap, "%d beginbfchar\n", len(chunk))
		for _, r := range chunk {
			glyph := arabicGlyphs[r]
			fmt.Fprintf(&widths, "%d [%d] ", glyph.id, glyph.width)
			fmt.Fprintf(&unicodeMap, "<%04X> <%04X>\n", glyph.id, r)
		}
		unicodeMap.WriteString("endbfchar\n")
	}
	toUnicode := "/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n" +
		"/CMapName /Eventin-Arabic def\n/CMapType 2 def\n" +
		"1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n" +
		unicodeMap.String() +
		"endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n"
	file := arabicFontStream()

	return []string{
		fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /EVNTIN+DejaVuSans /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>", firstID+1, firstID+4),
		fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /EVNTIN+DejaVuSans /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /CIDToGIDMap /Identity /W [ %s] >>", firstID+2, widths.String()),
		fmt.Sprintf("<< /Type /FontDescriptor /FontName /EVNTIN+DejaVuSans /Flags 4 /FontBBox [-103 -261 1285 1028] /ItalicAngle 0 /Ascent 928 /Descent -236 /CapHeight 729 /StemV 80 /FontFile2 %d 0 R >>", firstID+3),
		fmt.Sprintf("<< /Length %d /Length1 %d /Filter /FlateDecode >>\nstream\n%s\nendstream", len(file), len(arabicFontFile), file),
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(toUnicode), toUnicode),
	}
}
