package handlers

import (
	"io"
	"path/filepath"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

func readImportUpload(c fiber.Ctx) (string, []models.AttendeeImportRow, error) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return "", nil, apperr.New(apperr.KindBadRequest, "Pilih file CSV atau Excel (.xlsx) untuk diimpor.")
	}
	if fileHeader.Size > maxImportFileBytes {
		return "", nil, apperr.New(apperr.KindBadRequest, "Ukuran file maksimal 5 MB.")
	}
	f, err := fileHeader.Open()
	if err != nil {
		return "", nil, apperr.New(apperr.KindBadRequest, "File impor tidak dapat dibuka.")
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxImportFileBytes+1))
	if err != nil {
		return "", nil, apperr.New(apperr.KindBadRequest, "File impor tidak dapat dibaca.")
	}
	filename := filepath.Base(fileHeader.Filename)
	rows, err := parseImportFile(filename, raw)
	if err != nil {
		return "", nil, err
	}
	return filename, rows, nil
}

func (h *EventHandler) PreviewAttendeeImport(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	filename, rows, err := readImportUpload(c)
	if err != nil {
		return err
	}
	summary, err := h.repo().PreviewAttendeeImport(c.Context(), e.ID, filename, rows)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, summary)
}

func (h *EventHandler) CommitAttendeeImport(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	filename, rows, err := readImportUpload(c)
	if err != nil {
		return err
	}
	summary, err := h.repo().CommitAttendeeImport(c.Context(), e.ID, filename, rows, func() (string, string) {
		t := newTicket()
		return t.Token, t.Code
	})
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, summary)
}
