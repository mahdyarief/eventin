package handlers

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/repositories"
)

// ListRoles answers GET /admin/roles.
func (h *adminAccessHandler) ListRoles(c fiber.Ctx) error {
	roles, err := h.repo().ListRoles(c.Context())
	if err != nil {
		return err
	}
	return dtos.List(c, roles, dtos.ListMeta(len(roles), 0, len(roles)))
}

// GetRole answers GET /admin/roles/:id.
func (h *adminAccessHandler) GetRole(c fiber.Ctx) error {
	id, err := pathID(c, "role")
	if err != nil {
		return err
	}
	role, err := h.repo().GetRole(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.Get(c, role)
}

// CreateRole answers POST /admin/roles.
func (h *adminAccessHandler) CreateRole(c fiber.Ctx) error {
	var body dtos.RoleCreateBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	access, meta, err := actor(c)
	if err != nil {
		return err
	}

	in := repositories.RoleInput{Key: &body.Key, Name: &body.Name, Description: body.Description}
	id, err := h.repo().CreateRole(c.Context(), access, meta, in, body.Permissions)
	if err != nil {
		return err
	}
	role, err := h.repo().GetRole(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.Created(c, role, "role created")
}

// UpdateRole answers PATCH /admin/roles/:id.
func (h *adminAccessHandler) UpdateRole(c fiber.Ctx) error {
	id, err := pathID(c, "role")
	if err != nil {
		return err
	}
	var body dtos.RolePatchBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	access, meta, err := actor(c)
	if err != nil {
		return err
	}

	// An empty key or name means "unchanged"; the validator already drops
	// them, so do the same before they reach the NOT NULL/CHECK columns.
	in := repositories.RoleInput{Key: nonEmpty(body.Key), Name: nonEmpty(body.Name), Description: body.Description}
	if err := h.repo().UpdateRole(c.Context(), access, meta, id, in); err != nil {
		return err
	}
	role, err := h.repo().GetRole(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.Get(c, role)
}

// DeleteRole answers DELETE /admin/roles/:id.
func (h *adminAccessHandler) DeleteRole(c fiber.Ctx) error {
	id, err := pathID(c, "role")
	if err != nil {
		return err
	}
	_, meta, err := actor(c)
	if err != nil {
		return err
	}
	if err := h.repo().DeleteRole(c.Context(), meta, id); err != nil {
		return err
	}
	return dtos.Message(c, fiber.StatusOK, "role deleted")
}

// SetRolePermissions answers PUT /admin/roles/:id/permissions.
func (h *adminAccessHandler) SetRolePermissions(c fiber.Ctx) error {
	id, err := pathID(c, "role")
	if err != nil {
		return err
	}
	var body dtos.RolePermissionsBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	access, meta, err := actor(c)
	if err != nil {
		return err
	}
	if err := h.repo().SetRolePermissions(c.Context(), access, meta, id, body.Permissions); err != nil {
		return err
	}
	role, err := h.repo().GetRole(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.Get(c, role)
}

func nonEmpty(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
}
