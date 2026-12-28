package handlers

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
	"eventin/internal/repositories"
)

// adminUsersPerPage is the fixed page size of the user list.
const adminUsersPerPage = 20

// adminAccessHandler serves the user, role and audit endpoints of access
// management. Routes gate each endpoint with RequirePermission; the
// repository enforces the finer rules (escalation, last super user, ...).
type adminAccessHandler struct {
	app *app.Application
}

func (h *adminAccessHandler) repo() *repositories.AccessRepository {
	return &h.app.Repositories.Access
}

// actor returns the caller's access, which RequirePermission stored.
func actor(c fiber.Ctx) (permission.Access, repositories.AuditMeta, error) {
	access, ok := lib.ContextGetAccess(c)
	if !ok {
		return access, repositories.AuditMeta{}, apperr.ErrForbidden
	}
	return access, repositories.AuditMeta{ActorID: access.UserID, RequestID: middlewares.RequestID(c)}, nil
}

// ListUsers answers GET /admin/users?q=&role=&status=&page=.
func (h *adminAccessHandler) ListUsers(c fiber.Ctx) error {
	var q dtos.AdminUserQuery
	if err := lib.ValidateRequestQuery(c, &q); err != nil {
		return err
	}
	page := max(q.Page, 1)

	users, total, err := h.repo().ListUsers(c.Context(), repositories.UserFilter{
		Search: q.Q, RoleKey: q.Role, Status: q.Status,
		Offset: (page - 1) * adminUsersPerPage, Limit: adminUsersPerPage,
	})
	if err != nil {
		return err
	}
	return dtos.List(c, users, dtos.Metadata{"total": total, "page": page, "per_page": adminUsersPerPage})
}

// UpdateUser answers PATCH /admin/users/:id {role_id?, disabled?}.
func (h *adminAccessHandler) UpdateUser(c fiber.Ctx) error {
	id, err := pathID(c, "user")
	if err != nil {
		return err
	}
	var body dtos.AdminUserPatch
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	if body.RoleID == nil && body.Disabled == nil {
		return apperr.New(apperr.KindBadRequest, "role_id atau disabled wajib diisi")
	}
	access, meta, err := actor(c)
	if err != nil {
		return err
	}

	newlyDisabled, err := h.repo().UpdateUser(c.Context(), access, meta, id,
		repositories.UserChange{RoleID: body.RoleID, Disabled: body.Disabled})
	if err != nil {
		return err
	}
	if newlyDisabled {
		h.revokeSessions(c, id.String())
	}
	return dtos.Message(c, fiber.StatusOK, "user access updated")
}

// revokeSessions signs a disabled user out everywhere. A failure is logged,
// not returned: the change is committed and Authorization already refuses
// disabled accounts, so the sessions are dead either way.
func (h *adminAccessHandler) revokeSessions(c fiber.Ctx, uid string) {
	if h.app.Auth == nil {
		return
	}
	if err := h.app.Auth.CoreServices().SessionService.DeleteAllByUserID(c.Context(), uid); err != nil {
		h.app.Logger.Error("revoke sessions of disabled user", "user_id", uid, "request_id", middlewares.RequestID(c), "err", err)
	}
}

// permissionModule groups the catalog for the matrix UI.
type permissionModule struct {
	Module      string                  `json:"module"`
	Permissions []permission.Definition `json:"permissions"`
}

// Permissions answers GET /admin/permissions: the catalog grouped by module,
// in catalog order.
func (h *adminAccessHandler) Permissions(c fiber.Ctx) error {
	modules := []permissionModule{}
	for _, d := range permission.Catalog {
		last := len(modules) - 1
		if last < 0 || modules[last].Module != d.Module {
			modules = append(modules, permissionModule{Module: d.Module})
			last++
		}
		modules[last].Permissions = append(modules[last].Permissions, d)
	}
	return dtos.Get(c, modules)
}
