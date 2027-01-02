package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib/buildinfo"
	"eventin/internal/lib/storefront"
	"eventin/internal/models"
)

// Export answers GET /api/v1/storefront/export?revision=live.
func (h *storefrontHandler) Export(c fiber.Ctx) error {
	view, err := loadStorefrontView(c, h.repo(), c.Query("revision"))
	if err != nil {
		return err
	}
	doc := storefront.Export(toStorefrontConfig(view.Config), buildinfo.Version, time.Now())
	return dtos.OK(c, doc)
}

func toStorefrontConfig(cfg models.StorefrontConfig) storefront.Config {
	theme := make(map[string]string, len(cfg.Theme))
	for k, v := range cfg.Theme {
		theme[k] = v
	}
	return storefront.Config{
		SchemaVersion: cfg.SchemaVersion,
		Theme:         theme,
		SEO: storefront.SEO{
			Title:       cfg.SEO.Title,
			Description: cfg.SEO.Description,
		},
	}
}

// Import answers POST /api/v1/storefront/import and always creates a draft.
func (h *storefrontHandler) Import(c fiber.Ctx) error {
	var body dtos.StorefrontImportBody
	if err := readStorefrontJSON(c, &body); err != nil {
		return err
	}
	expected, err := requireNonNegativeInt(body.ExpectedRevision, "expected_revision")
	if err != nil {
		return err
	}
	trimmed := bytes.TrimSpace(body.Document)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return &storefront.ValidationError{
			Message: "Tema belum bisa disimpan. Perbaiki 1 masalah.",
			Issues: []storefront.Issue{{
				Path:    "document",
				Code:    storefront.CodeInvalidType,
				Message: "Dokumen storefront wajib diisi.",
			}},
		}
	}
	if len(trimmed) > storefront.MaxConfigBytes {
		return &storefront.ValidationError{
			Message: "Tema belum bisa disimpan. Perbaiki 1 masalah.",
			Issues: []storefront.Issue{{
				Path:    "document",
				Code:    storefront.CodeTooLong,
				Message: fmt.Sprintf("Ukuran dokumen melebihi batas %d byte.", storefront.MaxConfigBytes),
			}},
		}
	}
	meta, err := auditMeta(c)
	if err != nil {
		return err
	}
	view, err := h.repo().ImportDraft(c.Context(), meta, expected, "Impor konfigurasi", func(_ storefront.Config) (storefront.Config, error) {
		return storefront.Import(trimmed)
	})
	if err != nil {
		return err
	}
	return dtos.OK(c, view)
}

func parseStorefrontPatch(rawTheme, rawSEO json.RawMessage) (storefront.Patch, error) {
	var patch storefront.Patch
	var issues []storefront.Issue

	if theme, themeIssues := decodeStorefrontPatchMap(rawTheme, "theme", storefront.CodeInvalidHex); len(themeIssues) > 0 {
		issues = append(issues, themeIssues...)
	} else {
		patch.Theme = theme
	}

	if seo, seoIssues := decodeStorefrontPatchMap(rawSEO, "seo", storefront.CodeInvalidType); len(seoIssues) > 0 {
		issues = append(issues, seoIssues...)
	} else {
		patch.SEO = seo
	}

	if len(issues) > 0 {
		return storefront.Patch{}, &storefront.ValidationError{
			Message: fmt.Sprintf("Tema belum bisa disimpan. Perbaiki %d masalah.", len(issues)),
			Issues:  issues,
		}
	}
	return patch, nil
}

func decodeStorefrontPatchMap(raw json.RawMessage, prefix, badValueCode string) (map[string]*string, []storefront.Issue) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}

	dec := json.NewDecoder(bytes.NewReader(trimmed))
	tok, err := dec.Token()
	if err != nil {
		return nil, []storefront.Issue{{Path: prefix, Code: storefront.CodeInvalidJSON, Message: "Format JSON tidak valid."}}
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil, []storefront.Issue{{Path: prefix, Code: storefront.CodeInvalidType, Message: fmt.Sprintf("%s wajib berupa objek JSON.", prefix)}}
	}

	out := map[string]*string{}
	var issues []storefront.Issue
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, []storefront.Issue{{Path: prefix, Code: storefront.CodeInvalidJSON, Message: "Format JSON tidak valid."}}
		}
		key, _ := keyTok.(string)
		path := prefix + "." + key
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return nil, []storefront.Issue{{Path: path, Code: storefront.CodeInvalidJSON, Message: "Format JSON tidak valid."}}
		}
		if _, dup := out[key]; dup {
			issues = append(issues, storefront.Issue{
				Path:    path,
				Code:    storefront.CodeDuplicateKey,
				Message: fmt.Sprintf("Kunci %s muncul lebih dari sekali.", path),
			})
			continue
		}
		parsed, issue := decodePatchEntry(val, path, badValueCode)
		if issue != nil {
			issues = append(issues, *issue)
			continue
		}
		out[key] = parsed
	}

	if _, err := dec.Token(); err != nil {
		return nil, []storefront.Issue{{Path: prefix, Code: storefront.CodeInvalidJSON, Message: "Format JSON tidak valid."}}
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, []storefront.Issue{{Path: prefix, Code: storefront.CodeTrailingData, Message: "Data tambahan setelah objek JSON tidak diizinkan."}}
	}
	return out, issues
}

func decodePatchEntry(raw json.RawMessage, path, badValueCode string) (*string, *storefront.Issue) {
	trimmed := bytes.TrimSpace(raw)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var value string
	if err := json.Unmarshal(trimmed, &value); err != nil {
		msg := fmt.Sprintf("%s wajib berupa teks.", path)
		if badValueCode == storefront.CodeInvalidHex {
			msg = fmt.Sprintf("%s harus berupa warna hex 6 digit seperti #1c6b45.", path)
		}
		return nil, &storefront.Issue{Path: path, Code: badValueCode, Message: msg}
	}
	return &value, nil
}
