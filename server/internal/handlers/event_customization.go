package handlers

import (
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/eventcustom"
	"eventin/internal/models"
)

func validateEventLinks(links []models.EventLink) ([]models.EventLink, error) {
	if len(links) == 0 {
		return []models.EventLink{}, nil
	}
	if len(links) > eventcustom.MaxExtraLinks {
		return nil, apperr.New(apperr.KindBadRequest, "%s.", eventcustom.ErrTooManyLinks.Error())
	}
	normalized := make([]models.EventLink, 0, len(links))
	for _, link := range links {
		label, err := eventcustom.NormalizeLinkLabel(link.Label)
		if err != nil {
			return nil, apperr.New(apperr.KindBadRequest, "%s.", err.Error())
		}
		rawURL, err := eventcustom.NormalizeHTTPSURL(link.URL)
		if err != nil {
			return nil, apperr.New(apperr.KindBadRequest, "%s.", err.Error())
		}
		normalized = append(normalized, models.EventLink{Label: label, URL: rawURL})
	}
	return normalized, nil
}

func validateEventCustomization(e *models.Event) error {
	themeColor, err := eventcustom.NormalizeThemeColor(e.ThemeColor)
	if err != nil {
		return apperr.New(apperr.KindBadRequest, "%s.", err.Error())
	}
	ctaText, err := eventcustom.NormalizeCTAText(e.CTAText)
	if err != nil {
		return apperr.New(apperr.KindBadRequest, "%s.", err.Error())
	}
	links, err := validateEventLinks(e.ExtraLinks)
	if err != nil {
		return err
	}
	ticketInfo, err := eventcustom.NormalizeTicketHolderInfo(e.TicketHolderInfo)
	if err != nil {
		return apperr.New(apperr.KindBadRequest, "%s.", err.Error())
	}
	e.ThemeColor = themeColor
	e.CTAText = ctaText
	e.ExtraLinks = links
	e.TicketHolderInfo = ticketInfo
	return nil
}

// stripPublicEventSecrets removes ticket-holder-only and internal analytics fields from public event payloads.
func stripPublicEventSecrets(e *models.Event) {
	e.TicketHolderInfo = ""
	e.PageViews = 0
	e.ConversionRate = 0
	if e.ExtraLinks == nil {
		e.ExtraLinks = []models.EventLink{}
	}
}

func stripPublicEventsSecrets(events []models.Event) {
	for i := range events {
		stripPublicEventSecrets(&events[i])
	}
}

func cloneEventLinks(links []models.EventLink) []models.EventLink {
	if len(links) == 0 {
		return []models.EventLink{}
	}
	out := make([]models.EventLink, len(links))
	copy(out, links)
	return out
}
