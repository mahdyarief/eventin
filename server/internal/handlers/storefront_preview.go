package handlers

import (
	"errors"
	"math"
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
	State    string               `json:"state"`
	CSS      string               `json:"css"`
	SEO      models.StorefrontSEO `json:"seo"`
}

func invalidPreviewError() error {
	return apperr.New(apperr.KindNotFound, "%s", storefront.ErrInvalidPreviewToken.Error())
}

// CreatePreview answers POST /api/v1/storefront/revisions/:number/preview.
// Any existing revision (draft, live, or history) can be previewed so editors
// can inspect history entries as well as the active draft.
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
// By product decision, signed preview tokens stay valid until expiry even
// after a draft is replaced, discarded, published, or rolled back so history
// previews continue to work; only CSS, SEO, revision, and state are exposed
// (never notes, actors, or IDs). State lets the UI banner label draft, live,
// and history accurately. Every token or revision validation failure returns
// the same 404 message.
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
		var sve *storefront.ValidationError
		if errors.As(err, &sve) {
			return invalidPreviewError()
		}
		return err
	}
	cfg := toStorefrontConfig(view.Config)
	return dtos.OK(c, storefrontPreviewResponse{
		Revision: view.Revision,
		State:    previewRevisionState(view),
		CSS:      previewCSS(cfg),
		SEO:      view.Config.SEO,
	})
}

// previewRevisionState classifies a previewed revision, including revision 0
// when the built-in default configuration is currently live.
func previewRevisionState(view models.StorefrontView) string {
	if view.Revision == view.LiveRevision {
		return models.StorefrontStateLive
	}
	if view.DraftRevision != nil && view.Revision == *view.DraftRevision {
		return models.StorefrontStateDraft
	}
	return models.StorefrontStateHistory
}

// previewCSS always returns a full resolved .light-scope stylesheet so a draft
// that resets all tokens to defaults still overrides a customized live theme.
// storefront.CSS itself remains contracted to return "" for empty themes.
func previewCSS(cfg storefront.Config) string {
	if css := storefront.CSS(cfg); css != "" {
		return css
	}
	return storefront.CSS(storefront.Config{
		SchemaVersion: cfg.SchemaVersion,
		Theme:         storefront.Resolve(cfg),
		SEO:           cfg.SEO,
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
	if err != nil || n < 0 || n > math.MaxInt32 {
		return 0, apperr.New(apperr.KindBadRequest, "Nomor revisi harus berupa angka 0 sampai %d.", math.MaxInt32)
	}
	return n, nil
}
