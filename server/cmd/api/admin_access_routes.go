package main

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/handlers"
	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

// registerAdminAccessRoutes mounts user, role and audit management under
// /admin. Each route needs its permission; the repository applies the finer
// rules (no escalation, no self-change, a last active super user stays).
func registerAdminAccessRoutes(v1 fiber.Router, h *handlers.Handlers, m *middlewares.Middlewares) {
	idempotent := middlewares.Idempotency()
	admin := v1.Group("/admin", m.Authorization)
	usersView := m.RequirePermission(permission.UsersView)
	usersManage := m.RequirePermission(permission.UsersManage)
	rolesManage := m.RequirePermission(permission.RolesManage)

	admin.Get("/users", usersView, h.AdminAccess.ListUsers)
	admin.Post("/users", usersManage, idempotent, h.AdminAccess.CreateUser)
	admin.Patch("/users/:id", usersManage, idempotent, h.AdminAccess.UpdateUser)
	admin.Get("/permissions", usersView, h.AdminAccess.Permissions)

	admin.Get("/roles", usersView, h.AdminAccess.ListRoles)
	admin.Get("/roles/:id", usersView, h.AdminAccess.GetRole)
	admin.Post("/roles", rolesManage, idempotent, h.AdminAccess.CreateRole)
	admin.Patch("/roles/:id", rolesManage, idempotent, h.AdminAccess.UpdateRole)
	admin.Delete("/roles/:id", rolesManage, idempotent, h.AdminAccess.DeleteRole)
	admin.Put("/roles/:id/permissions", rolesManage, idempotent, h.AdminAccess.SetRolePermissions)

	admin.Get("/access-audit", m.RequirePermission(permission.AuditView), h.AdminAccess.ListAudit)
}
