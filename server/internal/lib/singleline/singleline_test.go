package singleline

import "testing"

func TestSingleLine(t *testing.T) {
	for _, tc := range []struct {
		in, clean string
		valid     bool
	}{
		{"Masjid Al-Ikhlas", "Masjid Al-Ikhlas", true},
		{"مسجد الإخلاص", "مسجد الإخلاص", true},
		{"Keluarga 👩‍👩‍👧", "Keluarga 👩‍👩‍👧", true},
		{"Masjid\r\nBcc: a@b.id", "Masjid  Bcc: a@b.id", false},
		{"a\x00b", "a b", false},
		{"a\tb\x7fc\u0085d", "a b c d", false},
		{"a\u2028b\u2029c", "a b c", false},
		{"\r\n", "", false},
	} {
		if got := Valid(tc.in); got != tc.valid {
			t.Errorf("Valid(%q) = %v", tc.in, got)
		}
		if got := Clean(tc.in); got != tc.clean || !Valid(got) {
			t.Errorf("Clean(%q) = %q, want %q", tc.in, got, tc.clean)
		}
	}
}
