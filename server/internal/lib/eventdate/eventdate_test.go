package eventdate

import (
	"testing"
	"time"
)

func TestFormat(t *testing.T) {
	at := time.Date(2027, 1, 31, 2, 0, 0, 0, time.UTC)
	cases := []struct {
		name                       string
		at                         time.Time
		timezone, hijri, end, want string
	}{
		{"both calendars", at, "Asia/Jakarta", "30 Rajab 1448 H", "Dzuhur", "Ahad, 31 Januari 2027 / 30 Rajab 1448 H · 09.00 WIB – Dzuhur"},
		{"no organizer text", at, "Asia/Jakarta", "", "", "Ahad, 31 Januari 2027 · 09.00 WIB"},
		{"unknown timezone", at, "Mars/Base", "", "", "Ahad, 31 Januari 2027 · 02.00 UTC"},
		{"zero time", time.Time{}, "Asia/Jakarta", "30 Rajab 1448 H", "", ""},
	}
	for _, c := range cases {
		if got := Format(c.at, c.timezone, c.hijri, c.end); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
