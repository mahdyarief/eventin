// Package rupiah renders an event's admission price the same way in emails and PDFs.
package rupiah

import (
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Format returns "Gratis" for 0, else e.g. "Rp50.000".
func Format(amount int) string {
	if amount == 0 {
		return "Gratis"
	}
	return message.NewPrinter(language.Indonesian).Sprintf("Rp%d", amount)
}
