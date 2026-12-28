package handlers

import (
	"crypto/rand"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/webhooks"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

// webhookHandler lets settings managers register outgoing webhooks.
type webhookHandler struct {
	app *app.Application
}

var errWebhookURL = apperr.New(apperr.KindBadRequest, "url must be a public http(s) address")

func (h *webhookHandler) repo() *repositories.WebhookRepository {
	return &h.app.Repositories.Webhook
}

// List answers GET /admin/webhooks; secrets are never listed.
func (h *webhookHandler) List(c fiber.Ctx) error {
	hooks, err := h.repo().List(c.Context())
	if err != nil {
		return err
	}
	return dtos.List(c, hooks, dtos.ListMeta(len(hooks), 0, len(hooks)))
}

// Create answers POST /admin/webhooks with the signing secret, shown this once.
func (h *webhookHandler) Create(c fiber.Ctx) error {
	var body dtos.WebhookCreateBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	if err := h.checkTarget(c, body.URL, body.Events); err != nil {
		return err
	}
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}
	secret := "whsec_" + rand.Text()
	hook, err := h.repo().Insert(c.Context(), models.Webhook{
		Name: body.Name, URL: body.URL, Events: body.Events, Active: true, CreatedBy: &uid,
	}, secret)
	if err != nil {
		return err
	}
	return dtos.Created(c, webhookCreated{Webhook: hook, Secret: secret}, "webhook created; store the secret now, it is not shown again")
}

// Update answers PATCH /admin/webhooks/:id.
func (h *webhookHandler) Update(c fiber.Ctx) error {
	id, err := pathID(c, "webhook")
	if err != nil {
		return err
	}
	var body dtos.WebhookPatchBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	hook, err := h.repo().Get(c.Context(), id)
	if err != nil {
		return err
	}
	applyWebhookPatch(&hook, body)
	if err := h.checkTarget(c, hook.URL, hook.Events); err != nil {
		return err
	}
	hook, err = h.repo().Update(c.Context(), hook)
	if err != nil {
		return err
	}
	return dtos.OK(c, hook)
}

// Delete answers DELETE /admin/webhooks/:id.
func (h *webhookHandler) Delete(c fiber.Ctx) error {
	return mutateByID(c, "webhook", h.repo().Delete, "webhook deleted")
}

// checkTarget validates the event list and refuses URLs that reach internal hosts.
func (h *webhookHandler) checkTarget(c fiber.Ctx, url string, events []string) error {
	if err := dtos.CheckTokens("events", events); err != nil {
		return err
	}
	if err := webhooks.ValidateURL(c.Context(), url); err != nil {
		return errWebhookURL
	}
	return nil
}

func applyWebhookPatch(hook *models.Webhook, body dtos.WebhookPatchBody) {
	if body.Name != nil && *body.Name != "" {
		hook.Name = *body.Name
	}
	if body.URL != nil {
		hook.URL = *body.URL
	}
	if body.Events != nil {
		hook.Events = *body.Events
	}
	if body.Active != nil {
		hook.Active = *body.Active
	}
}

// webhookCreated is the only response that carries the signing secret.
type webhookCreated struct {
	models.Webhook
	Secret string `json:"secret"`
}
