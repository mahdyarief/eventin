package handlers

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/lib/apperr"
)

// uploadDir returns the directory under the upload volume that holds one kind
// of uploaded file.
func uploadDir(a *app.Application, kind string) string {
	base := strings.TrimSpace(a.Config.App.UploadDir)
	if base == "" {
		base = "./uploads"
	}
	return filepath.Join(base, kind)
}

// readUploadedFile returns the multipart "file" part, reading at most limit
// bytes of it.
func readUploadedFile(c fiber.Ctx, limit int64, missing string, tooLarge error) ([]byte, error) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return nil, apperr.New(apperr.KindBadRequest, "%s", missing)
	}
	if fileHeader.Size > limit {
		return nil, tooLarge
	}
	src, err := fileHeader.Open()
	if err != nil {
		return nil, apperr.New(apperr.KindBadRequest, "File gambar tidak dapat dibuka.")
	}
	defer src.Close()
	raw, err := io.ReadAll(io.LimitReader(src, limit+1))
	if err != nil {
		return nil, apperr.New(apperr.KindBadRequest, "File gambar tidak dapat dibaca.")
	}
	return raw, nil
}

func contentTypeForImage(filename string) string {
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

// writeImageFile writes through a temporary file, so a reader never sees a
// partial image.
func writeImageFile(dir, filename string, raw []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create image dir: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".image-*")
	if err != nil {
		return fmt.Errorf("create temp image: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("write temp image: %w", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("chmod temp image: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close temp image: %w", err)
	}
	dest := filepath.Join(dir, filename)
	if err := os.Rename(tmpPath, dest); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("move image into place: %w", err)
	}
	return nil
}

// serveImage answers with a stored image. The caller has validated its name.
func serveImage(c fiber.Ctx, fullPath string) error {
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		return apperr.New(apperr.KindNotFound, "Gambar tidak ditemukan.")
	}
	c.Set("Content-Type", contentTypeForImage(fullPath))
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Cache-Control", "public, max-age=86400, immutable")
	return c.SendFile(fullPath)
}
