package handlers

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/lib/whatsapp"
	"eventin/internal/models"
)

type whatsappTemplateHandler struct{ app *app.Application }

func whatsappPlaceholders() []models.WhatsAppPlaceholder {
	out := make([]models.WhatsAppPlaceholder, len(whatsapp.SupportedPlaceholders))
	for i, p := range whatsapp.SupportedPlaceholders {
		out[i] = models.WhatsAppPlaceholder{
			Key:         p.Key,
			Label:       p.Label,
			Description: p.Description,
			Example:     p.Example,
		}
	}
	return out
}

func (h *whatsappTemplateHandler) GetDefault(c fiber.Ctx) error {
	rec, err := h.app.Repositories.WhatsAppTemplate.GetDefault(c.Context())
	if err != nil {
		return err
	}
	view := models.WhatsAppTemplateView{
		Body:         whatsapp.DefaultTemplate,
		DefaultBody:  whatsapp.DefaultTemplate,
		IsCustom:     false,
		Placeholders: whatsappPlaceholders(),
	}
	if rec != nil {
		view.Body = rec.Body
		view.IsCustom = true
		updatedAt := rec.UpdatedAt
		view.UpdatedAt = &updatedAt
	}
	return dtos.OK(c, view)
}

func (h *whatsappTemplateHandler) SaveDefault(c fiber.Ctx) error {
	var req models.WhatsAppTemplateRequest
	if err := readJSON(c, &req); err != nil {
		return err
	}
	uid, _ := lib.ContextGetUID(c)
	if req.Reset {
		if err := h.app.Repositories.WhatsAppTemplate.DeleteDefault(c.Context()); err != nil {
			return err
		}
		return dtos.OK(c, models.WhatsAppTemplateView{
			Body:         whatsapp.DefaultTemplate,
			DefaultBody:  whatsapp.DefaultTemplate,
			IsCustom:     false,
			Placeholders: whatsappPlaceholders(),
		})
	}
	validBody, err := whatsapp.ValidateTemplate(req.Body)
	if err != nil {
		return apperr.New(apperr.KindBadRequest, "%s.", err.Error())
	}
	rec, err := h.app.Repositories.WhatsAppTemplate.SaveDefault(c.Context(), validBody, uid)
	if err != nil {
		return err
	}
	updatedAt := rec.UpdatedAt
	return dtos.OK(c, models.WhatsAppTemplateView{
		Body:         rec.Body,
		DefaultBody:  whatsapp.DefaultTemplate,
		IsCustom:     rec.Body != whatsapp.DefaultTemplate,
		Placeholders: whatsappPlaceholders(),
		UpdatedAt:    &updatedAt,
	})
}

func (h *EventHandler) GetWhatsAppTemplate(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.EventsView)
	if err != nil {
		return err
	}
	defRec, err := h.app.Repositories.WhatsAppTemplate.GetDefault(c.Context())
	if err != nil {
		return err
	}
	defaultBody := whatsapp.DefaultTemplate
	if defRec != nil {
		defaultBody = defRec.Body
	}
	evRec, err := h.app.Repositories.WhatsAppTemplate.GetEvent(c.Context(), event.ID)
	if err != nil {
		return err
	}
	eventID := event.ID
	view := models.WhatsAppTemplateView{
		EventID:      &eventID,
		Body:         defaultBody,
		DefaultBody:  defaultBody,
		IsCustom:     false,
		Placeholders: whatsappPlaceholders(),
	}
	if evRec != nil {
		view.Body = evRec.Body
		view.IsCustom = true
		updatedAt := evRec.UpdatedAt
		view.UpdatedAt = &updatedAt
	}
	return dtos.OK(c, view)
}

func (h *EventHandler) SaveWhatsAppTemplate(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	var req models.WhatsAppTemplateRequest
	if err := readJSON(c, &req); err != nil {
		return err
	}
	uid, _ := lib.ContextGetUID(c)
	defRec, err := h.app.Repositories.WhatsAppTemplate.GetDefault(c.Context())
	if err != nil {
		return err
	}
	defaultBody := whatsapp.DefaultTemplate
	if defRec != nil {
		defaultBody = defRec.Body
	}
	eventID := event.ID
	if req.Reset {
		if err := h.app.Repositories.WhatsAppTemplate.DeleteEvent(c.Context(), event.ID); err != nil {
			return err
		}
		return dtos.OK(c, models.WhatsAppTemplateView{
			EventID:      &eventID,
			Body:         defaultBody,
			DefaultBody:  defaultBody,
			IsCustom:     false,
			Placeholders: whatsappPlaceholders(),
		})
	}
	validBody, err := whatsapp.ValidateTemplate(req.Body)
	if err != nil {
		return apperr.New(apperr.KindBadRequest, "%s.", err.Error())
	}
	rec, err := h.app.Repositories.WhatsAppTemplate.SaveEvent(c.Context(), event.ID, validBody, uid)
	if err != nil {
		return err
	}
	updatedAt := rec.UpdatedAt
	return dtos.OK(c, models.WhatsAppTemplateView{
		EventID:      &eventID,
		Body:         rec.Body,
		DefaultBody:  defaultBody,
		IsCustom:     true,
		Placeholders: whatsappPlaceholders(),
		UpdatedAt:    &updatedAt,
	})
}
