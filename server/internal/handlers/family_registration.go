package handlers

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

func normalizeFamilySettings(e *models.Event) error {
	if !e.AllowFamilyRegistration {
		e.MaxTicketsPerContact = models.MinTicketsPerContact
		return nil
	}
	if e.MaxTicketsPerContact < models.MinTicketsPerContact || e.MaxTicketsPerContact > models.MaxTicketsPerContact {
		return apperr.New(
			apperr.KindBadRequest,
			"Batas tiket per kontak harus antara %d dan %d.",
			models.MinTicketsPerContact, models.MaxTicketsPerContact,
		)
	}
	return nil
}

func validateMemberArea(raw string) (string, error) {
	area := strings.ToLower(strings.TrimSpace(raw))
	switch area {
	case "", models.AreaIkhwan, models.AreaAkhwat:
		return area, nil
	default:
		return "", apperr.New(apperr.KindBadRequest, "Pilihan area harus ikhwan atau akhwat.")
	}
}

func validateFamilyRegistration(req *models.FamilyRegistration) error {
	email, err := normalizeEmail(req.Email)
	if err != nil {
		return err
	}
	req.Email = email
	req.Phone = strings.TrimSpace(req.Phone)
	if len(req.Phone) > 32 {
		return apperr.New(apperr.KindBadRequest, "Periksa nama dan nomor telepon.")
	}
	req.Area, err = validateMemberArea(req.Area)
	if err != nil {
		return err
	}

	if len(req.MemberItems) > 0 {
		if len(req.MemberItems) > models.MaxTicketsPerContact {
			return apperr.New(
				apperr.KindBadRequest,
				"Maksimal %d anggota per pendaftaran keluarga.",
				models.MaxTicketsPerContact,
			)
		}
		items := make([]models.FamilyMemberInput, 0, len(req.MemberItems))
		names := make([]string, 0, len(req.MemberItems))
		for i, raw := range req.MemberItems {
			name := strings.TrimSpace(raw.Name)
			if name == "" || len(name) > 150 {
				return apperr.New(
					apperr.KindBadRequest,
					"Nama anggota ke-%d wajib diisi (maks. 150 karakter).",
					i+1,
				)
			}
			area, err := validateMemberArea(raw.Area)
			if err != nil {
				return err
			}
			items = append(items, models.FamilyMemberInput{Name: name, Area: area})
			names = append(names, name)
		}
		req.MemberItems = items
		req.Members = names
		return nil
	}

	if len(req.Members) == 0 {
		return apperr.New(apperr.KindBadRequest, "Tambahkan minimal satu nama peserta.")
	}
	if len(req.Members) > models.MaxTicketsPerContact {
		return apperr.New(
			apperr.KindBadRequest,
			"Maksimal %d anggota per pendaftaran keluarga.",
			models.MaxTicketsPerContact,
		)
	}
	cleaned := make([]string, 0, len(req.Members))
	for i, raw := range req.Members {
		name := strings.TrimSpace(raw)
		if name == "" || len(name) > 150 {
			return apperr.New(
				apperr.KindBadRequest,
				"Nama anggota ke-%d wajib diisi (maks. 150 karakter).",
				i+1,
			)
		}
		cleaned = append(cleaned, name)
	}
	req.Members = cleaned
	return nil
}

func (h *EventHandler) RegisterFamily(c fiber.Ctx) error {
	var req models.FamilyRegistration
	if err := readJSON(c, &req); err != nil {
		return err
	}
	if err := validateFamilyRegistration(&req); err != nil {
		return err
	}
	slug := c.Params("slug")
	event, err := h.repo().Public(c.Context(), slug)
	if err != nil {
		return err
	}
	if !event.AllowFamilyRegistration {
		return apperr.New(apperr.KindConflict, "Pendaftaran keluarga tidak diaktifkan untuk acara ini.")
	}
	if err = checkRequiredPhone(event, req.Phone); err != nil {
		return err
	}
	req.Answers, err = ValidateAnswers(event.FormFields, req.Answers)
	if err != nil {
		return err
	}

	tickets := make([]models.Ticket, len(req.Members))
	creds := make([]repositories.TicketCredential, len(req.Members))
	for i := range req.Members {
		t := newTicket()
		tickets[i] = t
		creds[i] = repositories.TicketCredential{Token: t.Token, Code: t.Code}
	}

	groupID, updatedEvent, assignments, err := h.repo().RegisterFamily(c.Context(), slug, req, creds)
	if err != nil {
		return err
	}
	if tmpl, tmplErr := h.app.Repositories.WhatsAppTemplate.EffectiveBody(c.Context(), updatedEvent.ID); tmplErr == nil {
		updatedEvent.WhatsAppTemplate = tmpl
	}

	if event.RequireApproval {
		for i := range tickets {
			assigned := assignments[i]
			tickets[i] = models.Ticket{
				Name:            req.Members[i],
				Event:           updatedEvent,
				SessionID:       assigned.SessionID,
				SessionTitle:    assigned.SessionTitle,
				Area:            assigned.Area,
				Gate:            assigned.Gate,
				ApprovalStatus:  models.ApprovalStatusPending,
				PendingApproval: true,
			}
		}
		batch := models.FamilyTicketBatch{
			GroupID:         groupID,
			Email:           req.Email,
			Event:           updatedEvent,
			Tickets:         tickets,
			PendingApproval: true,
		}
		c.Set("Cache-Control", "no-store")
		return dtos.Created(c, batch, fmt.Sprintf("%d pendaftaran keluarga diterima dan menunggu persetujuan admin.", len(batch.Tickets)))
	}

	for i := range tickets {
		assigned := assignments[i]
		tickets[i].Name = req.Members[i]
		tickets[i].Event = updatedEvent
		tickets[i].SessionID = assigned.SessionID
		tickets[i].SessionTitle = assigned.SessionTitle
		tickets[i].Area = assigned.Area
		tickets[i].Gate = assigned.Gate
		if err = h.prepareTicket(&tickets[i]); err != nil {
			return err
		}
	}

	batch := models.FamilyTicketBatch{
		GroupID: groupID,
		Email:   req.Email,
		Event:   updatedEvent,
		Tickets: tickets,
	}
	batch.EmailSent = h.sendFamilyTickets(req.Email, batch) == nil
	for i := range batch.Tickets {
		batch.Tickets[i].EmailSent = batch.EmailSent
	}
	c.Set("Cache-Control", "no-store")
	return dtos.Created(c, batch, fmt.Sprintf("%d tiket keluarga diterbitkan.", len(batch.Tickets)))
}
