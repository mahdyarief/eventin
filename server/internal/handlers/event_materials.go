package handlers

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/constant"
	"eventin/internal/lib/eventcustom"
	"eventin/internal/models"
)

const (
	maxMaterialPDFBytes      = 3 * 1024 * 1024 // fits inside Fiber's 4 MiB BodyLimit
	maxMaterialTitleRunes    = 200
	maxMaterialDescRunes     = 1000
	maxMaterialOrigNameRunes = 255
)

var (
	materialFilenamePattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.pdf$`)
	unsafeFilenameChars     = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)
)

type materialFields struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	MaterialType string `json:"material_type"`
	AccessPolicy string `json:"access_policy"`
	ExternalURL  string `json:"external_url"`
	SortOrder    int    `json:"sort_order"`
}

func (h *EventHandler) materialsDir() string {
	base := strings.TrimSpace(h.app.Config.App.UploadDir)
	if base == "" {
		base = "./uploads"
	}
	return filepath.Join(base, "materials")
}

func materialPathID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("materialId"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperr.New(apperr.KindBadRequest, "ID materi tidak valid.")
	}
	return id, nil
}

func validateMaterialType(raw string) (string, error) {
	t := strings.ToLower(strings.TrimSpace(raw))
	switch t {
	case models.MaterialTypePDF, models.MaterialTypeRecording:
		return t, nil
	default:
		return "", apperr.New(apperr.KindBadRequest, "Jenis materi harus pdf atau recording.")
	}
}

func validateMaterialAccessPolicy(raw, fallback string) (string, error) {
	policy := strings.ToLower(strings.TrimSpace(raw))
	if policy == "" {
		if fallback != "" {
			return fallback, nil
		}
		return models.MaterialAccessAttended, nil
	}
	if !models.IsValidMaterialAccessPolicy(policy) {
		return "", apperr.New(apperr.KindBadRequest, "Kebijakan akses materi harus public, attended, atau catch_up.")
	}
	return policy, nil
}

func validateMaterialText(in materialFields, fallbackPolicy string) (materialFields, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return materialFields{}, apperr.New(apperr.KindBadRequest, "Judul materi wajib diisi.")
	}
	if utf8.RuneCountInString(title) > maxMaterialTitleRunes {
		return materialFields{}, apperr.New(apperr.KindBadRequest, "Judul materi maksimal %d karakter.", maxMaterialTitleRunes)
	}
	desc := strings.TrimSpace(in.Description)
	if utf8.RuneCountInString(desc) > maxMaterialDescRunes {
		return materialFields{}, apperr.New(apperr.KindBadRequest, "Deskripsi materi maksimal %d karakter.", maxMaterialDescRunes)
	}
	mType, err := validateMaterialType(in.MaterialType)
	if err != nil {
		return materialFields{}, err
	}
	accessPolicy, err := validateMaterialAccessPolicy(in.AccessPolicy, fallbackPolicy)
	if err != nil {
		return materialFields{}, err
	}
	if in.SortOrder < 0 {
		return materialFields{}, apperr.New(apperr.KindBadRequest, "Urutan materi tidak boleh negatif.")
	}
	extURL := strings.TrimSpace(in.ExternalURL)
	if extURL != "" {
		extURL, err = eventcustom.NormalizeHTTPSURL(extURL)
		if err != nil {
			return materialFields{}, apperr.New(apperr.KindBadRequest, "%s.", err.Error())
		}
	}
	return materialFields{
		Title:        title,
		Description:  desc,
		MaterialType: mType,
		AccessPolicy: accessPolicy,
		ExternalURL:  extURL,
		SortOrder:    in.SortOrder,
	}, nil
}

func validateMaterialPDFBytes(raw []byte) error {
	if len(raw) == 0 {
		return apperr.New(apperr.KindBadRequest, "File PDF kosong.")
	}
	if len(raw) > maxMaterialPDFBytes {
		return apperr.New(apperr.KindBadRequest, "Ukuran file PDF maksimal 3 MB.")
	}
	if http.DetectContentType(raw) != "application/pdf" || !bytes.HasPrefix(raw, []byte("%PDF-")) {
		return apperr.New(apperr.KindBadRequest, "File harus berupa dokumen PDF yang valid.")
	}
	return nil
}

func sanitizePDFDisplayName(raw string) string {
	base := strings.TrimSpace(filepath.Base(raw))
	if base == "" || base == "." || base == "/" {
		return "materi.pdf"
	}
	if utf8.RuneCountInString(base) > maxMaterialOrigNameRunes {
		base = string([]rune(base)[:maxMaterialOrigNameRunes])
	}
	return base
}

func safeDownloadFilename(raw string) string {
	cleaned := unsafeFilenameChars.ReplaceAllString(sanitizePDFDisplayName(raw), "_")
	cleaned = strings.Trim(cleaned, "._")
	if cleaned == "" {
		return "materi.pdf"
	}
	if !strings.HasSuffix(strings.ToLower(cleaned), ".pdf") {
		return cleaned + ".pdf"
	}
	return cleaned
}

func writeMaterialFile(dir, filename string, raw []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create material dir: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".material-*")
	if err != nil {
		return fmt.Errorf("create temp material: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("write temp material: %w", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("chmod temp material: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close temp material: %w", err)
	}
	if err := os.Rename(tmpPath, filepath.Join(dir, filename)); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("move material into place: %w", err)
	}
	return nil
}

func removeMaterialFile(dir, filename string) {
	if !materialFilenamePattern.MatchString(filename) {
		return
	}
	_ = os.Remove(filepath.Join(dir, filename))
}

func isMultipartRequest(c fiber.Ctx) bool {
	return strings.HasPrefix(strings.ToLower(c.Get("Content-Type")), "multipart/form-data")
}

func readMaterialPayload(c fiber.Ctx) (materialFields, []byte, string, error) {
	if !isMultipartRequest(c) {
		var in materialFields
		if err := readJSON(c, &in); err != nil {
			return materialFields{}, nil, "", err
		}
		return in, nil, "", nil
	}
	sortOrder := 0
	if rawOrder := strings.TrimSpace(c.FormValue("sort_order")); rawOrder != "" {
		parsed, err := strconv.Atoi(rawOrder)
		if err != nil {
			return materialFields{}, nil, "", apperr.New(apperr.KindBadRequest, "Urutan materi harus berupa angka.")
		}
		sortOrder = parsed
	}
	in := materialFields{
		Title:        c.FormValue("title"),
		Description:  c.FormValue("description"),
		MaterialType: c.FormValue("material_type"),
		AccessPolicy: c.FormValue("access_policy"),
		ExternalURL:  c.FormValue("external_url"),
		SortOrder:    sortOrder,
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return in, nil, "", nil
	}
	if fileHeader.Size > maxMaterialPDFBytes {
		return materialFields{}, nil, "", apperr.New(apperr.KindBadRequest, "Ukuran file PDF maksimal 3 MB.")
	}
	src, err := fileHeader.Open()
	if err != nil {
		return materialFields{}, nil, "", apperr.New(apperr.KindBadRequest, "File PDF tidak dapat dibuka.")
	}
	defer src.Close()
	raw, err := io.ReadAll(io.LimitReader(src, maxMaterialPDFBytes+1))
	if err != nil {
		return materialFields{}, nil, "", apperr.New(apperr.KindBadRequest, "File PDF tidak dapat dibaca.")
	}
	if err := validateMaterialPDFBytes(raw); err != nil {
		return materialFields{}, nil, "", err
	}
	return in, raw, sanitizePDFDisplayName(fileHeader.Filename), nil
}

func validateMaterialSource(fields materialFields, hasNewFile, keepExistingFile bool) error {
	hasFile := hasNewFile || keepExistingFile
	if hasNewFile && fields.MaterialType != models.MaterialTypePDF {
		return apperr.New(apperr.KindBadRequest, "Unggahan file lokal hanya tersedia untuk materi PDF.")
	}
	if fields.ExternalURL != "" && hasNewFile {
		return apperr.New(apperr.KindBadRequest, "Pilih salah satu sumber materi: URL HTTPS atau unggah file PDF.")
	}
	if fields.ExternalURL == "" && !hasFile {
		return apperr.New(apperr.KindBadRequest, "Isi URL HTTPS atau unggah file PDF untuk materi ini.")
	}
	if fields.ExternalURL == "" && hasFile && fields.MaterialType != models.MaterialTypePDF {
		return apperr.New(apperr.KindBadRequest, "Materi rekaman harus menggunakan URL HTTPS.")
	}
	return nil
}

func (h *EventHandler) sendMaterialFile(c fiber.Ctx, m models.EventMaterial) error {
	if !materialFilenamePattern.MatchString(m.FileName) {
		return apperr.New(apperr.KindNotFound, "File materi tidak ditemukan.")
	}
	fullPath := filepath.Join(h.materialsDir(), m.FileName)
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		return apperr.New(apperr.KindNotFound, "File materi tidak ditemukan.")
	}
	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, safeDownloadFilename(m.OriginalName)))
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Cache-Control", "no-store")
	return c.SendFile(fullPath)
}

func (h *EventHandler) ListMaterials(c fiber.Ctx) error {
	e, err := h.managed(c, false)
	if err != nil {
		return err
	}
	items, err := h.repo().ListMaterials(c.Context(), e.ID)
	if err != nil {
		return err
	}
	return dtos.OK(c, items)
}

func (h *EventHandler) ensureAccessPolicyAllowed(c fiber.Ctx, requested, previous string) error {
	if requested == models.MaterialAccessAttended || requested == previous {
		return nil
	}
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}
	role, err := h.app.Repositories.User.Role(c.Context(), uid)
	if err != nil || role != constant.RoleSuperUser {
		return apperr.New(apperr.KindForbidden, "Hanya super user yang dapat memperluas kebijakan akses materi.")
	}
	return nil
}

func (h *EventHandler) CreateMaterial(c fiber.Ctx) error {
	e, err := h.managed(c, true)
	if err != nil {
		return err
	}
	rawIn, fileBytes, origName, err := readMaterialPayload(c)
	if err != nil {
		return err
	}
	fields, err := validateMaterialText(rawIn, models.MaterialAccessAttended)
	if err != nil {
		return err
	}
	if err := h.ensureAccessPolicyAllowed(c, fields.AccessPolicy, models.MaterialAccessAttended); err != nil {
		return err
	}
	hasFile := len(fileBytes) > 0
	if err := validateMaterialSource(fields, hasFile, false); err != nil {
		return err
	}
	item := models.EventMaterial{
		Title:        fields.Title,
		Description:  fields.Description,
		MaterialType: fields.MaterialType,
		AccessPolicy: fields.AccessPolicy,
		ExternalURL:  fields.ExternalURL,
		SortOrder:    fields.SortOrder,
	}
	if hasFile {
		item.FileName = uuid.NewString() + ".pdf"
		item.OriginalName = origName
		item.FileSize = int64(len(fileBytes))
		if err := writeMaterialFile(h.materialsDir(), item.FileName, fileBytes); err != nil {
			return err
		}
	}
	created, err := h.repo().CreateMaterial(c.Context(), e.ID, item)
	if err != nil {
		removeMaterialFile(h.materialsDir(), item.FileName)
		return err
	}
	return dtos.Created(c, created, "Materi acara ditambahkan.")
}

func (h *EventHandler) UpdateMaterial(c fiber.Ctx) error {
	e, err := h.managed(c, true)
	if err != nil {
		return err
	}
	materialID, err := materialPathID(c)
	if err != nil {
		return err
	}
	existing, err := h.repo().GetMaterial(c.Context(), e.ID, materialID)
	if err != nil {
		return err
	}
	rawIn, fileBytes, origName, err := readMaterialPayload(c)
	if err != nil {
		return err
	}
	fields, err := validateMaterialText(rawIn, existing.AccessPolicy)
	if err != nil {
		return err
	}
	if err := h.ensureAccessPolicyAllowed(c, fields.AccessPolicy, existing.AccessPolicy); err != nil {
		return err
	}
	hasNewFile := len(fileBytes) > 0
	keepExistingFile := !hasNewFile && fields.ExternalURL == "" && existing.FileName != ""
	if err := validateMaterialSource(fields, hasNewFile, keepExistingFile); err != nil {
		return err
	}
	next := models.EventMaterial{
		Title:        fields.Title,
		Description:  fields.Description,
		MaterialType: fields.MaterialType,
		AccessPolicy: fields.AccessPolicy,
		ExternalURL:  fields.ExternalURL,
		SortOrder:    fields.SortOrder,
	}
	var newFileName string
	if keepExistingFile {
		next.FileName = existing.FileName
		next.OriginalName = existing.OriginalName
		next.FileSize = existing.FileSize
	}
	if hasNewFile {
		newFileName = uuid.NewString() + ".pdf"
		next.FileName = newFileName
		next.OriginalName = origName
		next.FileSize = int64(len(fileBytes))
		if err := writeMaterialFile(h.materialsDir(), newFileName, fileBytes); err != nil {
			return err
		}
	}
	updated, previousFile, err := h.repo().UpdateMaterial(c.Context(), e.ID, materialID, next)
	if err != nil {
		removeMaterialFile(h.materialsDir(), newFileName)
		return err
	}
	if previousFile != "" {
		removeMaterialFile(h.materialsDir(), previousFile)
	}
	return dtos.OK(c, updated)
}

func (h *EventHandler) DeleteMaterial(c fiber.Ctx) error {
	e, err := h.managed(c, true)
	if err != nil {
		return err
	}
	materialID, err := materialPathID(c)
	if err != nil {
		return err
	}
	fileName, err := h.repo().DeleteMaterial(c.Context(), e.ID, materialID)
	if err != nil {
		return err
	}
	removeMaterialFile(h.materialsDir(), fileName)
	return dtos.OK(c, fiber.Map{"id": materialID, "deleted": true})
}

func (h *EventHandler) DownloadAdminMaterialFile(c fiber.Ctx) error {
	e, err := h.managed(c, false)
	if err != nil {
		return err
	}
	materialID, err := materialPathID(c)
	if err != nil {
		return err
	}
	m, err := h.repo().GetMaterial(c.Context(), e.ID, materialID)
	if err != nil {
		return err
	}
	return h.sendMaterialFile(c, m)
}

func (h *EventHandler) ListPublicMaterials(c fiber.Ctx) error {
	var body struct {
		Token string `json:"token"`
	}
	if err := readJSON(c, &body); err != nil {
		return err
	}
	if err := validateTicketToken(body.Token); err != nil {
		return err
	}
	eventID, err := h.repo().ResolveCheckedInEventForTicket(c.Context(), c.Params("slug"), body.Token)
	if err != nil {
		return err
	}
	items, err := h.repo().ListMaterials(c.Context(), eventID)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, items)
}

func (h *EventHandler) DownloadPublicMaterialFile(c fiber.Ctx) error {
	materialID, err := materialPathID(c)
	if err != nil {
		return err
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := readJSON(c, &body); err != nil {
		return err
	}
	if err := validateTicketToken(body.Token); err != nil {
		return err
	}
	eventID, err := h.repo().ResolveCheckedInEventForTicket(c.Context(), c.Params("slug"), body.Token)
	if err != nil {
		return err
	}
	m, err := h.repo().GetMaterial(c.Context(), eventID, materialID)
	if err != nil {
		return err
	}
	return h.sendMaterialFile(c, m)
}
