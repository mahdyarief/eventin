package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/storefront"
	"eventin/internal/models"
)

type storefrontPreviewBody struct {
	Token string `json:"token"`
}

type storefrontPreviewLinkResponse struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

type storefrontPreviewResponse struct {
	Revision int                  `json:"revision"`
	CSS      string               `json:"css"`
	SEO      models.StorefrontSEO `json:"seo"`
}

func invalidPreviewError() error {
	return apperr.New(apperr.KindNotFound, "%s", storefront.ErrInvalidPreviewToken.Error())
}

// CreatePreview answers POST /api/v1/storefront/revisions/:number/preview.
func (h *storefrontHandler) CreatePreview(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	number, err := parseRevisionParam(c.Params("number"))
	if err != nil {
		return err
	}
	if _, err := h.repo().GetNumber(c.Context(), number); err != nil {
		return err
	}
	expiresAt := time.Now().UTC().Add(storefront.PreviewTokenTTL)
	token := storefront.NewPreviewToken(h.app.Config.App.Secret, number, expiresAt)
	if token == "" {
		return apperr.New(apperr.KindInternal, "Gagal membuat tautan pratinjau.")
	}
	origin := strings.TrimRight(h.app.Config.TicketOrigin(), "/")
	return dtos.OK(c, storefrontPreviewLinkResponse{
		URL:       origin + "/#preview=" + token,
		ExpiresAt: expiresAt,
	})
}

// Preview answers the public POST /api/v1/storefront/preview endpoint.
// Every token failure and missing revision returns the same 404 message.
func (h *storefrontHandler) Preview(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	var body storefrontPreviewBody
	if err := readStorefrontJSON(c, &body); err != nil {
		return invalidPreviewError()
	}
	revision, err := storefront.ParsePreviewToken(h.app.Config.App.Secret, body.Token, time.Now().UTC())
	if err != nil {
		return invalidPreviewError()
	}
	view, err := h.repo().GetNumber(c.Context(), revision)
	if err != nil {
		if status, _ := apperr.From(err); status == http.StatusNotFound {
			return invalidPreviewError()
		}
		return err
	}
	cfg := toStorefrontConfig(view.Config)
	return dtos.OK(c, storefrontPreviewResponse{
		Revision: view.Revision,
		CSS:      storefront.CSS(cfg),
		SEO:      view.Config.SEO,
	})
}

func parseRevisionParam(raw string) (int, error) {
	if raw == "" {
		return 0, apperr.New(apperr.KindBadRequest, "Nomor revisi harus berupa angka >= 0.")
	}
	for i := range len(raw) {
		if raw[i] < '0' || raw[i] > '9' {
			return 0, apperr.New(apperr.KindBadRequest, "Nomor revisi harus berupa angka >= 0.")
		}
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, apperr.New(apperr.KindBadRequest, "Nomor revisi harus berupa angka >= 0.")
	}
	return n, nil
}
