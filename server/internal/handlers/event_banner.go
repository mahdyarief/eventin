package handlers

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/eventcustom"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

const (
	maxBannerBytes = 3 * 1024 * 1024 // 3 MiB, fits within Fiber's 4 MiB BodyLimit with multipart overhead
)

func decorateEvent(e *models.Event) {
	e.BannerURL = eventcustom.BannerURL(e.BannerFile)
	e.ConversionRate = calculateConversionRate(e.Registered, e.PageViews)
}

func decorateEvents(events []models.Event) {
	for i := range events {
		decorateEvent(&events[i])
	}
}

func (h *EventHandler) bannerDir() string {
	return uploadDir(h.app, "events")
}

func errBannerTooLarge() error {
	return apperr.New(apperr.KindBadRequest, "Ukuran poster atau banner maksimal 3 MB.")
}

func detectBannerType(raw []byte) (ext, contentType string, err error) {
	if len(raw) == 0 {
		return "", "", apperr.New(apperr.KindBadRequest, "File gambar kosong.")
	}
	if len(raw) > maxBannerBytes {
		return "", "", errBannerTooLarge()
	}
	detected := http.DetectContentType(raw)
	switch detected {
	case "image/jpeg":
		return ".jpg", "image/jpeg", nil
	case "image/png":
		return ".png", "image/png", nil
	case "image/webp":
		return ".webp", "image/webp", nil
	default:
		return "", "", apperr.New(apperr.KindBadRequest, "Format gambar tidak didukung. Gunakan JPG, PNG, atau WebP.")
	}
}

func removeBannerFile(dir, filename string) {
	if !eventcustom.BannerFilenamePattern.MatchString(filename) {
		return
	}
	_ = os.Remove(filepath.Join(dir, filename))
}

func (h *EventHandler) UploadBanner(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return keyReachError(c, err)
	}
	write, err := eventWrite(c, e)
	if err != nil {
		return err
	}
	raw, err := readUploadedFile(c, maxBannerBytes,
		"Pilih file gambar poster atau banner (JPG, PNG, atau WebP).", errBannerTooLarge())
	if err != nil {
		return err
	}
	ext, _, err := detectBannerType(raw)
	if err != nil {
		return err
	}
	if err := checkKeyPoster(c, raw); err != nil {
		return err
	}
	dir := h.bannerDir()
	filename := uuid.NewString() + ext
	if err := writeImageFile(dir, filename, raw); err != nil {
		return err
	}
	previous, err := h.repo().SetBanner(c.Context(), e.ID, filename, write)
	if err != nil {
		removeBannerFile(dir, filename)
		return err
	}
	if previous != "" && previous != filename {
		removeBannerFile(dir, previous)
	}
	updated, err := h.authorizeEventID(c, e.ID, permission.EventsEdit)
	if err != nil {
		return err
	}
	decorateEvent(&updated)
	return dtos.OK(c, updated)
}

func (h *EventHandler) DeleteBanner(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return keyReachError(c, err)
	}
	write, err := eventWrite(c, e)
	if err != nil {
		return err
	}
	previous, err := h.repo().SetBanner(c.Context(), e.ID, "", write)
	if err != nil {
		return err
	}
	removeBannerFile(h.bannerDir(), previous)
	updated, err := h.authorizeEventID(c, e.ID, permission.EventsEdit)
	if err != nil {
		return err
	}
	decorateEvent(&updated)
	return dtos.OK(c, updated)
}

func (h *EventHandler) ServeBanner(c fiber.Ctx) error {
	filename := c.Params("filename")
	if !eventcustom.BannerFilenamePattern.MatchString(filename) {
		return apperr.New(apperr.KindNotFound, "Gambar tidak ditemukan.")
	}
	return serveImage(c, filepath.Join(h.bannerDir(), filename))
}
