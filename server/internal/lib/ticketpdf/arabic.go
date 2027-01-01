package ticketpdf

import (
	"slices"
	"strings"
	"unicode"
)

type arabicGlyph struct {
	id    int
	width int // 1/1000 em
}

// joiningForms holds a letter's isolated, final, initial and medial shapes.
// Letters that never join the following one only have the first two.
type joiningForms []rune

// arabicForms is derived from Unicode's Arabic Presentation Forms-B block, which
// lists the shapes of U+0621..U+064A consecutively in code point order.
var arabicForms = buildArabicForms()

func buildArabicForms() map[rune]joiningForms {
	const tatweel = '\u0640'
	forms := map[rune]joiningForms{tatweel: {tatweel, tatweel, tatweel, tatweel}}
	next := rune(0xFE80)
	add := func(first, last rune, count int) {
		for letter := first; letter <= last; letter++ {
			for range count {
				forms[letter] = append(forms[letter], next)
				next++
			}
		}
	}
	add(0x0621, 0x0621, 1)
	add(0x0622, 0x0625, 2)
	add(0x0626, 0x0626, 4)
	add(0x0627, 0x0627, 2)
	add(0x0628, 0x0628, 4)
	add(0x0629, 0x0629, 2)
	add(0x062A, 0x062E, 4)
	add(0x062F, 0x0632, 2)
	add(0x0633, 0x063A, 4)
	add(0x0641, 0x0647, 4)
	add(0x0648, 0x0649, 2)
	add(0x064A, 0x064A, 4)
	return forms
}

// lamAlef maps an alef to its mandatory ligature with a preceding lam
// (isolated shape; the final shape is the next code point).
var lamAlef = map[rune]rune{0x0622: 0xFEF5, 0x0623: 0xFEF7, 0x0625: 0xFEF9, 0x0627: 0xFEFB}

func isArabicLetter(r rune) bool {
	return len(arabicForms[r]) > 0
}

// isArabicText reports whether only the embedded Arabic font can draw r.
// shortcut: harakat and non-Arabic-language letters (Persian, Jawi) are dropped,
// add them to the font subset and the forms table when an organizer needs them.
func isArabicText(r rune) bool {
	_, drawable := arabicGlyphs[r]
	return isArabicLetter(r) || (drawable && r > unicode.MaxLatin1)
}

type textRun struct {
	text   string
	arabic bool
}

// splitRuns separates Arabic phrases from Latin text, ordering mixed text the
// way browsers do.
func splitRuns(text string) []textRun {
	runes := []rune(text)
	var runs []textRun
	for start := 0; start < len(runes); {
		first := start
		for first < len(runes) && !isArabicText(runes[first]) {
			first++
		}
		if first > start {
			runs = append(runs, textRun{text: string(runes[start:first])})
		}
		end := arabicPhraseEnd(runes, first)
		if end > first {
			runs = append(runs, textRun{text: string(runes[first:end]), arabic: true})
		}
		start = end
	}
	return runs
}

// arabicPhraseEnd finds where the phrase starting at first ends. Following
// numbers, the bracket closing one opened inside it, and anything in between
// belong to the phrase; other trailing punctuation does not.
func arabicPhraseEnd(runes []rune, first int) int {
	end := first
	openBrackets := 0
	for i := first; i < len(runes) && !isLatinLetter(runes[i]); i++ {
		r := runes[i]
		closes := openBrackets > 0 && (r == ')' || r == ']')
		if r == '(' || r == '[' {
			openBrackets++
		}
		if closes {
			openBrackets--
		}
		if closes || isArabicText(r) || unicode.IsDigit(r) {
			end = i + 1
		}
	}
	return end
}

func isLatinLetter(r rune) bool {
	return unicode.IsLetter(r) && !isArabicText(r)
}

// shapeArabic replaces letters with the shape required by their neighbours.
func shapeArabic(text string) []rune {
	runes := []rune(text)
	shaped := make([]rune, 0, len(runes))
	joinsNext := false // whether the previous letter connects to this one
	for i := 0; i < len(runes); i++ {
		forms := arabicForms[runes[i]]
		if len(forms) == 0 {
			shaped = append(shaped, runes[i])
			joinsNext = false
			continue
		}
		var following rune
		if i+1 < len(runes) {
			following = runes[i+1]
		}
		if ligature, ok := lamAlef[following]; ok && runes[i] == 'ل' {
			if joinsNext {
				ligature++
			}
			shaped = append(shaped, ligature)
			joinsNext = false
			i++
			continue
		}
		joined := joinsNext && len(forms) > 1
		joinsNext = len(forms) == 4 && len(arabicForms[following]) > 1
		shaped = append(shaped, pickForm(forms, joined, joinsNext))
	}
	return shaped
}

func pickForm(forms joiningForms, joinsPrevious, joinsNext bool) rune {
	switch {
	case joinsPrevious && joinsNext:
		return forms[3]
	case joinsNext:
		return forms[2]
	case joinsPrevious:
		return forms[1]
	default:
		return forms[0]
	}
}

var mirroredBrackets = strings.NewReplacer("(", ")", ")", "(", "[", "]", "]", "[", "<", ">", ">", "<")

// visualArabic returns the glyph order from left to right, as PDF draws it.
// Numbers keep their own left-to-right order.
func visualArabic(text string) []rune {
	visual := shapeArabic(mirroredBrackets.Replace(text))
	slices.Reverse(visual)
	for start := 0; start < len(visual); start++ {
		end := start
		for end < len(visual) && unicode.IsDigit(visual[end]) {
			end++
		}
		slices.Reverse(visual[start:end])
		start = max(start, end-1)
	}
	return visual
}
