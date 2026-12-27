package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

const (
	maxBannerBytes  = 3 * 1024 * 1024 // 3 MiB, fits within Fiber's 4 MiB BodyLimit with multipart overhead
	bannerURLPrefix = "/api/v1/media/events/"
)

var bannerFilenamePattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.(jpg|png|webp)$`)

func bannerURL(filename string) string {
	if filename == "" || !bannerFilenamePattern.MatchString(filename) {
		return ""
	}
	return bannerURLPrefix + filename
}

func decorateEvent(e *models.Event) {
	e.BannerURL = bannerURL(e.BannerFile)
	e.ConversionRate = calculateConversionRate(e.Registered, e.PageViews)
}

func decorateEvents(events []models.Event) {
	for i := range events {
		decorateEvent(&events[i])
	}
}

func (h *EventHandler) bannerDir() string {
	base := strings.TrimSpace(h.app.Config.App.UploadDir)
	if base == "" {
		base = "./uploads"
	}
	return filepath.Join(base, "events")
}

func detectBannerType(raw []byte) (ext, contentType string, err error) {
	if len(raw) == 0 {
		return "", "", apperr.New(apperr.KindBadRequest, "File gambar kosong.")
	}
	if len(raw) > maxBannerBytes {
		return "", "", apperr.New(apperr.KindBadRequest, "Ukuran poster atau banner maksimal 3 MB.")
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

func contentTypeForBanner(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".jpg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}

func writeBannerFile(dir, filename string, raw []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create banner dir: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".banner-*")
	if err != nil {
		return fmt.Errorf("create temp banner: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("write temp banner: %w", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("chmod temp banner: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close temp banner: %w", err)
	}
	dest := filepath.Join(dir, filename)
	if err := os.Rename(tmpPath, dest); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("move banner into place: %w", err)
	}
	return nil
}

func removeBannerFile(dir, filename string) {
	if !bannerFilenamePattern.MatchString(filename) {
		return
	}
	_ = os.Remove(filepath.Join(dir, filename))
}

func (h *EventHandler) UploadBanner(c fiber.Ctx) error {
	e, err := h.managed(c, true)
	if err != nil {
		return err
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return apperr.New(apperr.KindBadRequest, "Pilih file gambar poster atau banner (JPG, PNG, atau WebP).")
	}
	if fileHeader.Size > maxBannerBytes {
		return apperr.New(apperr.KindBadRequest, "Ukuran poster atau banner maksimal 3 MB.")
	}
	src, err := fileHeader.Open()
	if err != nil {
		return apperr.New(apperr.KindBadRequest, "File gambar tidak dapat dibuka.")
	}
	defer src.Close()
	raw, err := io.ReadAll(io.LimitReader(src, maxBannerBytes+1))
	if err != nil {
		return apperr.New(apperr.KindBadRequest, "File gambar tidak dapat dibaca.")
	}
	ext, _, err := detectBannerType(raw)
	if err != nil {
		return err
	}
	dir := h.bannerDir()
	filename := uuid.NewString() + ext
	if err := writeBannerFile(dir, filename, raw); err != nil {
		return err
	}
	previous, err := h.repo().SetBanner(c.Context(), e.ID, filename)
	if err != nil {
		removeBannerFile(dir, filename)
		return err
	}
	if previous != "" && previous != filename {
		removeBannerFile(dir, previous)
	}
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return err
	}
	updated, err := h.repo().Managed(c.Context(), uid, e.ID)
	if err != nil {
		return err
	}
	decorateEvent(&updated)
	return dtos.OK(c, updated)
}

func (h *EventHandler) DeleteBanner(c fiber.Ctx) error {
	e, err := h.managed(c, true)
	if err != nil {
		return err
	}
	previous, err := h.repo().SetBanner(c.Context(), e.ID, "")
	if err != nil {
		return err
	}
	removeBannerFile(h.bannerDir(), previous)
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return err
	}
	updated, err := h.repo().Managed(c.Context(), uid, e.ID)
	if err != nil {
		return err
	}
	decorateEvent(&updated)
	return dtos.OK(c, updated)
}

func (h *EventHandler) ServeBanner(c fiber.Ctx) error {
	filename := c.Params("filename")
	if !bannerFilenamePattern.MatchString(filename) {
		return apperr.New(apperr.KindNotFound, "Gambar tidak ditemukan.")
	}
	fullPath := filepath.Join(h.bannerDir(), filename)
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		return apperr.New(apperr.KindNotFound, "Gambar tidak ditemukan.")
	}
	c.Set("Content-Type", contentTypeForBanner(filename))
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Cache-Control", "public, max-age=86400, immutable")
	return c.SendFile(fullPath)
}
