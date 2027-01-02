package middlewares

import (
	"net/http"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
)

var errAccountDisabled = apperr.New(apperr.KindForbidden, "Akun Anda dinonaktifkan.")

// RequirePermission lets a request through only when the signed-in user holds
// every given permission globally; a superuser holds all. It runs after
// Authorization. Per-event access (event_staff) is checked by the handlers.
func (m *Middlewares) RequirePermission(perms ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		access, err := m.loadAccess(c)
		if err != nil {
			return err
		}
		if !access.HasAll(perms...) {
			return apperr.ErrForbidden
		}
		return c.Next()
	}
}

// RequireAnyPermission lets a request through when the caller holds at least
// one of the given permissions globally; a superuser holds all.
func (m *Middlewares) RequireAnyPermission(anyOf ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		access, err := m.loadAccess(c)
		if err != nil {
			return err
		}
		for _, perm := range anyOf {
			if access.Has(perm) {
				return c.Next()
			}
		}
		return apperr.ErrForbidden
	}
}

// loadAccess returns the signed-in user's global access, loading it once per
// request and storing it in the context. A user without a mirror row gets no
// permission, like a member.
func (m *Middlewares) loadAccess(c fiber.Ctx) (permission.Access, error) {
	if access, ok := lib.ContextGetAccess(c); ok {
		return access, nil
	}

	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return permission.Access{}, apperr.ErrUnauthorized
	}

	access, err := m.app.Repositories.Access.Load(c.Context(), uid)
	if status, _ := apperr.From(err); err != nil && status == http.StatusNotFound {
		access, err = permission.Access{UserID: uid}, nil
	}
	if err != nil {
		return permission.Access{}, err
	}

	lib.ContextSetAccess(c, access)
	return access, nil
}
