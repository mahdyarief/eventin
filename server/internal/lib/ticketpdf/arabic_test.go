package ticketpdf

import (
	"bytes"
	"slices"
	"testing"
)

const honorific = "حفظه الله"

func TestVisualArabicShapesAndReverses(t *testing.T) {
	cases := []struct{ name, text, want string }{
		// heh-final lam-medial lam-initial alef | heh zah feh hah, right to left.
		{"honorific", honorific, "\uFEEA\uFEE0\uFEDF\uFE8D \uFEEA\uFEC8\uFED4\uFEA3"},
		{"lam-alef ligature", "سلام", "\uFEE1\uFEFC\uFEB3"},
		{"non-joining letters", "دار", "\uFEAD\uFE8D\uFEA9"},
		{"numbers keep their order", "باب 12", "12 \uFE8F\uFE8E\uFE91"},
		{"brackets are mirrored", "(دار)", "(\uFEAD\uFE8D\uFEA9)"},
	}
	for _, c := range cases {
		if got := string(visualArabic(c.text)); got != c.want {
			t.Errorf("%s: got %+q, want %+q", c.name, got, c.want)
		}
	}
}

func TestArabicFormsHaveGlyphs(t *testing.T) {
	for letter, forms := range arabicForms {
		for _, form := range forms {
			if _, ok := arabicGlyphs[form]; !ok {
				t.Errorf("%+q: form %+q is missing from the font", letter, form)
			}
		}
	}
}

func TestSplitRuns(t *testing.T) {
	cases := []struct {
		text string
		want []textRun
	}{
		{"M.Ag. " + honorific + ", Lc.", []textRun{{text: "M.Ag. "}, {text: honorific, arabic: true}, {text: ", Lc."}}},
		{"Kajian باب (دار 12)", []textRun{{text: "Kajian "}, {text: "باب (دار 12)", arabic: true}}},
		{"Kajian (دار)", []textRun{{text: "Kajian ("}, {text: "دار", arabic: true}, {text: ")"}}},
		{"Kajian 12", []textRun{{text: "Kajian 12"}}},
	}
	for _, c := range cases {
		if got := splitRuns(c.text); !slices.Equal(got, c.want) {
			t.Errorf("%q: got %+v, want %+v", c.text, got, c.want)
		}
	}
}

func TestArabicFontIsEmbeddedOnlyWhenUsed(t *testing.T) {
	ticket := sampleTicket("Budi", "CODE", "tok_arabic")
	plain, err := RenderSingle(ticket)
	if err != nil {
		t.Fatal(err)
	}
	ticket.Speaker += " " + honorific
	arabic, err := RenderSingle(ticket)
	if err != nil {
		t.Fatal(err)
	}
	assertValidPDF(t, arabic, 1)
	if bytes.Contains(plain, []byte("/FontFile2")) {
		t.Error("a ticket without Arabic must not carry the font")
	}
	if !bytes.Contains(arabic, []byte("/FontFile2")) || !bytes.Contains(arabic, []byte("<"+arabicHex(visualArabic(honorific))+"> Tj")) {
		t.Error("the honorific must be drawn with the embedded font")
	}
}

func TestSanitizeTextIsIdempotent(t *testing.T) {
	const text = "Café " + honorific
	if got := sanitizeText(sanitizeText(text)); got != text {
		t.Errorf("got %q, want %q", got, text)
	}
}
