package handlers

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/emailtpl"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

type emailTemplateHandler struct{ app *app.Application }

func emailPlaceholders() []models.EmailPlaceholder {
	out := make([]models.EmailPlaceholder, len(emailtpl.SupportedPlaceholders))
	for i, p := range emailtpl.SupportedPlaceholders {
		out[i] = models.EmailPlaceholder{
			Key:         p.Key,
			Label:       p.Label,
			Description: p.Description,
			Example:     p.Example,
		}
	}
	return out
}

func sampleEmailData(ctx context.Context, a *app.Application) emailtpl.TemplateData {
	org, err := a.Repositories.Organizer.Get(ctx)
	if err != nil || org == nil {
		return emailtpl.SampleData("", "", "")
	}
	data := emailtpl.SampleData(org.AppName, org.Name, org.Contact)
	data.LogoURL = EmailBranding(org, a.Config.TicketOrigin()).LogoURL
	return data
}

func buildEmailTemplateView(ctx context.Context, a *app.Application, subject, body, defSubj, defBody string, isCustom bool) models.EmailTemplateView {
	rendered := emailtpl.RenderDocument(subject, body, sampleEmailData(ctx, a))
	return models.EmailTemplateView{
		Subject:      subject,
		BodyHTML:     body,
		DefaultSubj:  defSubj,
		DefaultBody:  defBody,
		PreviewSubj:  rendered.Subject,
		PreviewHTML:  rendered.HTML,
		IsCustom:     isCustom,
		Placeholders: emailPlaceholders(),
	}
}

func (h *emailTemplateHandler) GetDefault(c fiber.Ctx) error {
	rec, err := h.app.Repositories.EmailTemplate.GetDefault(c.Context())
	if err != nil {
		return err
	}
	subj, body := emailtpl.DefaultSubject, emailtpl.DefaultBodyHTML
	isCustom := false
	if rec != nil {
		subj, body = rec.Subject, rec.BodyHTML
		isCustom = true
	}
	view := buildEmailTemplateView(c.Context(), h.app, subj, body, emailtpl.DefaultSubject, emailtpl.DefaultBodyHTML, isCustom)
	if rec != nil {
		updatedAt := rec.UpdatedAt
		view.UpdatedAt = &updatedAt
	}
	return dtos.OK(c, view)
}

func (h *emailTemplateHandler) SaveDefault(c fiber.Ctx) error {
	var req models.EmailTemplateRequest
	if err := readJSON(c, &req); err != nil {
		return err
	}
	uid, _ := lib.ContextGetUID(c)
	if req.Reset {
		if err := h.app.Repositories.EmailTemplate.DeleteDefault(c.Context()); err != nil {
			return err
		}
		view := buildEmailTemplateView(c.Context(), h.app, emailtpl.DefaultSubject, emailtpl.DefaultBodyHTML, emailtpl.DefaultSubject, emailtpl.DefaultBodyHTML, false)
		return dtos.OK(c, view)
	}
	cleanSubj, cleanBody, err := emailtpl.ValidateTemplate(req.Subject, req.BodyHTML)
	if err != nil {
		return apperr.New(apperr.KindBadRequest, "%s.", err.Error())
	}
	rec, err := h.app.Repositories.EmailTemplate.SaveDefault(c.Context(), cleanSubj, cleanBody, uid)
	if err != nil {
		return err
	}
	isCustom := rec.Subject != emailtpl.DefaultSubject || rec.BodyHTML != emailtpl.DefaultBodyHTML
	view := buildEmailTemplateView(c.Context(), h.app, rec.Subject, rec.BodyHTML, emailtpl.DefaultSubject, emailtpl.DefaultBodyHTML, isCustom)
	updatedAt := rec.UpdatedAt
	view.UpdatedAt = &updatedAt
	return dtos.OK(c, view)
}

// Preview renders a server-sanitized branded HTML preview without persisting it.
func (h *emailTemplateHandler) Preview(c fiber.Ctx) error {
	var req models.EmailTemplateRequest
	if err := readJSON(c, &req); err != nil {
		return err
	}
	cleanSubj, cleanBody, err := emailtpl.ValidateTemplate(req.Subject, req.BodyHTML)
	if err != nil {
		return apperr.New(apperr.KindBadRequest, "%s.", err.Error())
	}
	rendered := emailtpl.RenderDocument(cleanSubj, cleanBody, sampleEmailData(c.Context(), h.app))
	return dtos.OK(c, models.EmailTemplatePreviewResponse{
		Subject: rendered.Subject,
		HTML:    rendered.HTML,
		Text:    rendered.Text,
	})
}

func (h *EventHandler) GetEmailTemplate(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	defRec, err := h.app.Repositories.EmailTemplate.GetDefault(c.Context())
	if err != nil {
		return err
	}
	defSubj, defBody := emailtpl.DefaultSubject, emailtpl.DefaultBodyHTML
	if defRec != nil {
		defSubj, defBody = defRec.Subject, defRec.BodyHTML
	}
	evRec, err := h.app.Repositories.EmailTemplate.GetEvent(c.Context(), event.ID)
	if err != nil {
		return err
	}
	subj, body := defSubj, defBody
	isCustom := false
	if evRec != nil {
		subj, body = evRec.Subject, evRec.BodyHTML
		isCustom = true
	}
	view := buildEmailTemplateView(c.Context(), h.app, subj, body, defSubj, defBody, isCustom)
	eventID := event.ID
	view.EventID = &eventID
	if evRec != nil {
		updatedAt := evRec.UpdatedAt
		view.UpdatedAt = &updatedAt
	}
	return dtos.OK(c, view)
}

func (h *EventHandler) SaveEmailTemplate(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	var req models.EmailTemplateRequest
	if err := readJSON(c, &req); err != nil {
		return err
	}
	uid, _ := lib.ContextGetUID(c)
	defRec, err := h.app.Repositories.EmailTemplate.GetDefault(c.Context())
	if err != nil {
		return err
	}
	defSubj, defBody := emailtpl.DefaultSubject, emailtpl.DefaultBodyHTML
	if defRec != nil {
		defSubj, defBody = defRec.Subject, defRec.BodyHTML
	}
	eventID := event.ID
	if req.Reset {
		if err := h.app.Repositories.EmailTemplate.DeleteEvent(c.Context(), event.ID); err != nil {
			return err
		}
		view := buildEmailTemplateView(c.Context(), h.app, defSubj, defBody, defSubj, defBody, false)
		view.EventID = &eventID
		return dtos.OK(c, view)
	}
	cleanSubj, cleanBody, err := emailtpl.ValidateTemplate(req.Subject, req.BodyHTML)
	if err != nil {
		return apperr.New(apperr.KindBadRequest, "%s.", err.Error())
	}
	rec, err := h.app.Repositories.EmailTemplate.SaveEvent(c.Context(), event.ID, cleanSubj, cleanBody, uid)
	if err != nil {
		return err
	}
	view := buildEmailTemplateView(c.Context(), h.app, rec.Subject, rec.BodyHTML, defSubj, defBody, true)
	view.EventID = &eventID
	updatedAt := rec.UpdatedAt
	view.UpdatedAt = &updatedAt
	return dtos.OK(c, view)
}
