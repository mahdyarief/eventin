package handlers

import (
	"time"

	"eventin/internal/lib/apperr"
)

const (
	minEventYear = 2000
	maxEventYear = 2100
)

// checkEventDate bounds a date of an event, session or shift by its UTC year,
// which is how it is stored and sent. JSON cannot carry a year past 9999, so
// one such row would fail every list that includes it.
func checkEventDate(label string, at time.Time) error {
	if year := at.UTC().Year(); year < minEventYear || year > maxEventYear {
		return apperr.New(apperr.KindBadRequest, "%s harus antara tahun %d dan %d (UTC).", label, minEventYear, maxEventYear)
	}
	return nil
}

// checkPeriodDates bounds the start and end of a session or shift.
func checkPeriodDates(label string, startsAt, endsAt time.Time) error {
	if err := checkEventDate(label+": waktu mulai", startsAt); err != nil {
		return err
	}
	return checkEventDate(label+": waktu selesai", endsAt)
}
