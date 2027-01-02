package handlers

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/storefront"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

type storefrontHandler struct {
	app *app.Application
}

func (h *storefrontHandler) repo() *repositories.StorefrontRepository {
	return &h.app.Repositories.Storefront
}

// Get answers GET /api/v1/storefront?revision=live|draft|<n>.
func (h *storefrontHandler) Get(c fiber.Ctx) error {
	view, err := loadStorefrontView(c, h.repo(), c.Query("revision"))
	if err != nil {
		return err
	}
	return dtos.OK(c, view)
}

// PatchDraft answers PATCH /api/v1/storefront/draft.
func (h *storefrontHandler) PatchDraft(c fiber.Ctx) error {
	var body dtos.StorefrontPatchDraftBody
	if err := readStorefrontJSON(c, &body); err != nil {
		return err
	}
	expected, err := requireNonNegativeInt(body.ExpectedRevision, "expected_revision")
	if err != nil {
		return err
	}
	note := strings.TrimSpace(body.Note)
	if utf8.RuneCountInString(note) > dtos.StorefrontMaxNoteRunes {
		return &storefront.ValidationError{
			Message: "Tema belum bisa disimpan. Perbaiki 1 masalah.",
			Issues: []storefront.Issue{{
				Path:    "note",
				Code:    storefront.CodeTooLong,
				Message: fmt.Sprintf("Catatan maksimal %d karakter.", dtos.StorefrontMaxNoteRunes),
			}},
		}
	}
	patch, err := parseStorefrontPatch(body.Theme, body.SEO)
	if err != nil {
		return err
	}
	meta, err := auditMeta(c)
	if err != nil {
		return err
	}
	// Apply runs inside the repository transaction after locking storefront_state.
	view, err := h.repo().UpdateDraft(c.Context(), meta, expected, note, func(base storefront.Config) (storefront.Config, error) {
		return storefront.Apply(base, patch)
	})
	if err != nil {
		return err
	}
	return dtos.OK(c, view)
}

// DiscardDraft answers DELETE /api/v1/storefront/draft.
func (h *storefrontHandler) DiscardDraft(c fiber.Ctx) error {
	var body dtos.StorefrontDiscardDraftBody
	if err := readStorefrontJSON(c, &body); err != nil {
		return err
	}
	expected, err := requireNonNegativeInt(body.ExpectedRevision, "expected_revision")
	if err != nil {
		return err
	}
	meta, err := auditMeta(c)
	if err != nil {
		return err
	}
	view, err := h.repo().DiscardDraft(c.Context(), meta, expected)
	if err != nil {
		return err
	}
	return dtos.OK(c, view)
}

// Publish answers POST /api/v1/storefront/publish.
func (h *storefrontHandler) Publish(c fiber.Ctx) error {
	var body dtos.StorefrontPublishBody
	if err := readStorefrontJSON(c, &body); err != nil {
		return err
	}
	revision, err := requireNonNegativeInt(body.Revision, "revision")
	if err != nil {
		return err
	}
	meta, err := auditMeta(c)
	if err != nil {
		return err
	}
	view, err := h.repo().Publish(c.Context(), meta, revision)
	if err != nil {
		return err
	}
	return dtos.OK(c, view)
}

// Rollback answers POST /api/v1/storefront/rollback.
func (h *storefrontHandler) Rollback(c fiber.Ctx) error {
	var body dtos.StorefrontRollbackBody
	if err := readStorefrontJSON(c, &body); err != nil {
		return err
	}
	revision, err := requireNonNegativeInt(body.Revision, "revision")
	if err != nil {
		return err
	}
	expectedLive, err := requireNonNegativeInt(body.ExpectedLiveRevision, "expected_live_revision")
	if err != nil {
		return err
	}
	meta, err := auditMeta(c)
	if err != nil {
		return err
	}
	view, err := h.repo().Rollback(c.Context(), meta, revision, expectedLive)
	if err != nil {
		return err
	}
	return dtos.OK(c, view)
}

// ListRevisions answers GET /api/v1/storefront/revisions?limit=&before=.
func (h *storefrontHandler) ListRevisions(c fiber.Ctx) error {
	limit, before, err := dtos.ParseStorefrontHistoryQuery(c.Query("limit"), c.Query("before"))
	if err != nil {
		return err
	}
	items, nextBefore, err := h.repo().ListRevisions(c.Context(), limit, before)
	if err != nil {
		return err
	}
	return dtos.List(c, items, dtos.Metadata{"next_before": nextBefore})
}

func loadStorefrontView(c fiber.Ctx, repo *repositories.StorefrontRepository, rawRevision string) (models.StorefrontView, error) {
	kind, number, err := dtos.ParseStorefrontRevisionQuery(rawRevision)
	if err != nil {
		return models.StorefrontView{}, err
	}
	switch kind {
	case dtos.StorefrontRevisionKindDraft:
		return repo.GetDraft(c.Context())
	case dtos.StorefrontRevisionKindNumbered:
		return repo.GetNumber(c.Context(), number)
	default:
		return repo.GetLive(c.Context())
	}
}

func readStorefrontJSON(c fiber.Ctx, dst any) error {
	if err := json.Unmarshal(c.Body(), dst); err != nil {
		return apperr.New(apperr.KindBadRequest, "Format data tidak valid.")
	}
	return nil
}

func requireNonNegativeInt(v *int, field string) (int, error) {
	if v == nil || *v < 0 {
		return 0, apperr.New(apperr.KindBadRequest, "%s wajib diisi dengan angka >= 0.", field)
	}
	return *v, nil
}
