package handlers

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

const (
	maxEventInfoRunes = 250
	minPhoneDigits    = 8
	maxPhoneDigits    = 15 // E.164
)

// normalizeEventInfo trims the organizer-supplied event facts. The text is
// kept verbatim otherwise: the Hijri date is never recomputed or corrected.
func normalizeEventInfo(e *models.Event) error {
	for _, field := range []*string{&e.Subtitle, &e.OrganizerName, &e.HijriDate, &e.EndTimeLabel} {
		*field = strings.TrimSpace(*field)
		if utf8.RuneCountInString(*field) > maxEventInfoRunes {
			return apperr.New(apperr.KindBadRequest, "Subjudul, penyelenggara, tanggal Hijriah dan waktu selesai maksimal %d karakter.", maxEventInfoRunes)
		}
	}
	return nil
}

func countDigits(s string) int {
	digits := 0
	for _, r := range s {
		if unicode.IsDigit(r) {
			digits++
		}
	}
	return digits
}

// checkRequiredPhone enforces an event's mandatory WhatsApp number on public
// sign-ups. Events without the rule keep the phone optional and unvalidated.
func checkRequiredPhone(e models.Event, phone string) error {
	if !e.RequirePhone {
		return nil
	}
	digits := countDigits(phone)
	if !phonePattern.MatchString(phone) || digits < minPhoneDigits || digits > maxPhoneDigits {
		return apperr.New(apperr.KindBadRequest, "Nomor WhatsApp aktif wajib diisi dengan nomor yang valid.")
	}
	return nil
}
