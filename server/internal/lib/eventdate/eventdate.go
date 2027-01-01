// Package eventdate renders an event's schedule the same way in emails, PDFs
// and page metadata.
package eventdate

import (
	"fmt"
	"strings"
	"time"
)

var (
	days   = [...]string{"Ahad", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	months = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
)

// Format returns e.g. "Ahad, 31 Januari 2027 / 30 Rajab 1448 H · 09.00 WIB – Dzuhur".
// hijriDate and endTimeLabel are the organizer's own text, never computed here,
// and are left out when empty.
func Format(startsAt time.Time, timezone, hijriDate, endTimeLabel string) string {
	if startsAt.IsZero() {
		return ""
	}
	loc, err := time.LoadLocation(strings.TrimSpace(timezone))
	if err != nil {
		loc = time.UTC
	}
	at := startsAt.In(loc)
	date := fmt.Sprintf("%s, %d %s %d", days[at.Weekday()], at.Day(), months[at.Month()-1], at.Year())
	if hijriDate != "" {
		date += " / " + hijriDate
	}
	clock := at.Format("15.04 MST")
	if endTimeLabel != "" {
		clock += " – " + endTimeLabel
	}
	return date + " · " + clock
}
