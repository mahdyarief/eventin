package handlers

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/siteimage"
	"eventin/internal/models"
)

// imageProcessTimeout covers the wait for other uploads and the decode. The
// request context does not end when the client disconnects, so this is what
// stops abandoned work.
const imageProcessTimeout = 10 * time.Second

func (h *organizerHandler) UploadLogo(c fiber.Ctx) error {
	return h.uploadImage(c, models.OrganizerLogo, siteimage.Process)
}
func (h *organizerHandler) DeleteLogo(c fiber.Ctx) error {
	return h.setImage(c, models.OrganizerLogo, "")
}
func (h *organizerHandler) UploadIcon(c fiber.Ctx) error {
	return h.uploadImage(c, models.OrganizerIcon, siteimage.Process)
}
func (h *organizerHandler) DeleteIcon(c fiber.Ctx) error {
	return h.setImage(c, models.OrganizerIcon, "")
}
func (h *organizerHandler) UploadHero(c fiber.Ctx) error {
	return h.uploadImage(c, models.OrganizerHero, siteimage.ProcessPhoto)
}
func (h *organizerHandler) DeleteHero(c fiber.Ctx) error {
	return h.setImage(c, models.OrganizerHero, "")
}

// SetHeroHidden turns the home page picture off or back on.
func (h *organizerHandler) SetHeroHidden(c fiber.Ctx) error {
	var body struct {
		Hidden *bool `json:"hidden"`
	}
	if err := readJSON(c, &body); err != nil {
		return err
	}
	if body.Hidden == nil {
		return apperr.New(apperr.KindBadRequest, "hidden wajib diisi dengan true atau false.")
	}
	meta, err := auditMeta(c)
	if err != nil {
		return err
	}
	profile, err := h.app.Repositories.Organizer.SetHeroHidden(c.Context(), meta, *body.Hidden)
	if err != nil {
		return err
	}
	return dtos.OK(c, profile)
}

func (h *organizerHandler) imageDir() string {
	return uploadDir(h.app, "site")
}

func (h *organizerHandler) uploadImage(c fiber.Ctx, kind models.OrganizerImage, process func(context.Context, []byte) (siteimage.Image, error)) error {
	raw, err := readUploadedFile(c, siteimage.MaxBytes, "Pilih file gambar (PNG atau JPG).", siteimage.ErrTooLarge())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(c.Context(), imageProcessTimeout)
	defer cancel()
	img, err := process(ctx, raw)
	if err != nil {
		return err
	}

	filename := uuid.NewString() + img.Ext
	files := map[string][]byte{filename: img.Content}
	for side, icon := range img.Icons {
		files[siteimage.IconFile(filename, side)] = icon
	}
	for name, content := range files {
		if err := writeImageFile(h.imageDir(), name, content); err != nil {
			h.removeImage(filename)
			return err
		}
	}
	if err := h.setImage(c, kind, filename); err != nil {
		h.removeImage(filename)
		return err
	}
	return nil
}

// setImage points the profile at filename, then drops the files it replaced.
func (h *organizerHandler) setImage(c fiber.Ctx, kind models.OrganizerImage, filename string) error {
	meta, err := auditMeta(c)
	if err != nil {
		return err
	}
	profile, previous, err := h.app.Repositories.Organizer.SetImage(c.Context(), meta, kind, filename)
	if err != nil {
		return err
	}
	h.removeImage(previous)
	return dtos.OK(c, profile)
}

func (h *organizerHandler) removeImage(filename string) {
	for _, name := range siteimage.Files(filename) {
		_ = os.Remove(filepath.Join(h.imageDir(), name))
	}
}

// ServeImage answers GET /media/site/:filename for the logo, icon and rendered icons.
func (h *organizerHandler) ServeImage(c fiber.Ctx) error {
	filename := c.Params("filename")
	if filename == siteimage.CurrentLogo {
		return h.serveCurrentLogo(c)
	}
	if !siteimage.IsServable(filename) {
		return apperr.New(apperr.KindNotFound, "Gambar tidak ditemukan.")
	}
	return h.serveSiteImage(c, filename)
}

// serveSiteImage lets other origins show the image: webmail and link previews
// embed it, and the default policy is same-origin.
func (h *organizerHandler) serveSiteImage(c fiber.Ctx, filename string) error {
	c.Set("Cross-Origin-Resource-Policy", "cross-origin")
	return serveImage(c, filepath.Join(h.imageDir(), filename))
}

func (h *organizerHandler) serveCurrentLogo(c fiber.Ctx) error {
	profile, err := h.app.Repositories.Organizer.Get(c.Context())
	if err != nil {
		return err
	}
	if profile == nil || profile.LogoURL == "" {
		return apperr.New(apperr.KindNotFound, "Gambar tidak ditemukan.")
	}
	if err := h.serveSiteImage(c, path.Base(profile.LogoURL)); err != nil {
		return err
	}
	// Unlike an upload's own URL, this one changes what it shows.
	c.Set("Cache-Control", "public, max-age=3600")
	return nil
}
