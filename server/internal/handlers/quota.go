package handlers

import (
	"math"
	"strings"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func normalizeAreaQuotaSettings(e *models.Event) error {
	e.IkhwanGate = strings.TrimSpace(e.IkhwanGate)
	e.AkhwatGate = strings.TrimSpace(e.AkhwatGate)
	if !e.EnableAreaQuota {
		e.IkhwanCapacity = nil
		e.AkhwatCapacity = nil
		e.IkhwanGate = ""
		e.AkhwatGate = ""
		return nil
	}
	if len(e.IkhwanGate) > 150 || len(e.AkhwatGate) > 150 {
		return apperr.New(apperr.KindBadRequest, "Nama gerbang area maksimal 150 karakter.")
	}
	if e.IkhwanCapacity != nil && *e.IkhwanCapacity < 0 {
		return apperr.New(apperr.KindBadRequest, "Kuota area ikhwan tidak boleh negatif.")
	}
	if e.AkhwatCapacity != nil && *e.AkhwatCapacity < 0 {
		return apperr.New(apperr.KindBadRequest, "Kuota area akhwat tidak boleh negatif.")
	}
	if exceedsInt32(e.IkhwanCapacity) || exceedsInt32(e.AkhwatCapacity) {
		return apperr.New(apperr.KindBadRequest, "Kuota area maksimal 2.147.483.647.")
	}
	return nil
}

// exceedsInt32 reports a count that its integer column cannot hold.
func exceedsInt32(n *int) bool {
	return n != nil && *n > math.MaxInt32
}

func formatTicketArea(area string) string {
	switch strings.ToLower(strings.TrimSpace(area)) {
	case models.AreaIkhwan:
		return "Ikhwan"
	case models.AreaAkhwat:
		return "Akhwat"
	default:
		return ""
	}
}
