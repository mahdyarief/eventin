package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

type replaceFormFieldsRequest struct {
	Fields []models.EventFormField `json:"fields"`
}

func cloneFormFields(src []models.EventFormField) []models.EventFormField {
	if len(src) == 0 {
		return nil
	}
	out := make([]models.EventFormField, len(src))
	for i, f := range src {
		copyField := f
		copyField.ID = uuid.Nil
		copyField.EventID = uuid.Nil
		copyField.SortOrder = i
		if f.Options != nil {
			copyField.Options = append([]string(nil), f.Options...)
		}
		if f.ShowIf != nil {
			cond := *f.ShowIf
			if f.ShowIf.Values != nil {
				cond.Values = append([]string(nil), f.ShowIf.Values...)
			}
			copyField.ShowIf = &cond
		}
		if f.Eligibility != nil {
			elig := *f.Eligibility
			if f.Eligibility.Values != nil {
				elig.Values = append([]string(nil), f.Eligibility.Values...)
			}
			if f.Eligibility.Number != nil {
				n := *f.Eligibility.Number
				elig.Number = &n
			}
			copyField.Eligibility = &elig
		}
		out[i] = copyField
	}
	return out
}

func (h *EventHandler) FormFields(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsView)
	if err != nil {
		return err
	}
	fields, err := h.repo().ListFormFields(c.Context(), e.ID)
	if err != nil {
		return err
	}
	return dtos.OK(c, fields)
}

func (h *EventHandler) ReplaceFormFields(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	var req replaceFormFieldsRequest
	if err = readJSON(c, &req); err != nil {
		return err
	}
	validated, err := ValidateFields(req.Fields)
	if err != nil {
		return err
	}
	saved, err := h.repo().ReplaceFormFields(c.Context(), e.ID, validated)
	if err != nil {
		return err
	}
	return dtos.OK(c, saved)
}
