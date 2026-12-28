package handlers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func seriesMaterialDir(uploadDir string) string {
	base := strings.TrimSpace(uploadDir)
	if base == "" {
		base = "./uploads"
	}
	return filepath.Join(base, "materials")
}

// streamSeriesMaterial sends either a JSON {"url": "..."} payload for HTTPS links
// or streams the stored PDF file, never exposing internal file paths.
func streamSeriesMaterial(c fiber.Ctx, uploadDir string, res models.MaterialOpenResult) error {
	c.Set("Cache-Control", "no-store")
	if strings.TrimSpace(res.ExternalURL) != "" {
		return dtos.OK(c, fiber.Map{"url": res.ExternalURL})
	}
	if !materialFilenamePattern.MatchString(res.FileName) {
		return apperr.New(apperr.KindNotFound, "File materi tidak ditemukan.")
	}
	fullPath := filepath.Join(seriesMaterialDir(uploadDir), res.FileName)
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		return apperr.New(apperr.KindNotFound, "File materi tidak ditemukan.")
	}
	c.Set("Content-Type", pdfContentType)
	c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, safeDownloadFilename(res.OriginalName)))
	c.Set("X-Content-Type-Options", "nosniff")
	return c.SendFile(fullPath)
}
