package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

// callerAccess returns the signed-in user's global access, which the
// Authorization middleware loaded for this request.
func callerAccess(c fiber.Ctx) (permission.Access, error) {
	access, ok := lib.ContextGetAccess(c)
	if !ok {
		return permission.Access{}, apperr.ErrUnauthorized
	}
	return access, nil
}

// seesAllEvents reports whether the user reaches every event; without global
// events.view only the user's event_staff assignments count. An API key reaches
// what its creator does.
func seesAllEvents(access permission.Access) bool {
	return access.ReachesAllEvents || access.Has(permission.EventsView)
}

// canInEvent is the single per-event rule: a global permission, or what the
// user's event_staff role grants inside that event, bounded by the API key's
// scope when the request uses a key.
func canInEvent(access permission.Access, staffRole, perm string) bool {
	return access.InScope(perm) &&
		(access.Has(perm) || permission.EventStaffPerms(staffRole).Has(perm))
}

// globalCheckinRole is the event role a caller without an event_staff row acts
// with when scanning: global check-in override behaves like a manager.
func globalCheckinRole(c fiber.Ctx) string {
	access, _ := lib.ContextGetAccess(c)
	switch {
	case access.Has(permission.CheckinOverride):
		return permission.EventRoleManager
	case access.Has(permission.CheckinScan):
		return permission.EventRoleStaff
	default:
		return ""
	}
}

// authorizeEvent loads the event named by the :id path parameter and checks
// that the caller holds perm in it.
func (h *EventHandler) authorizeEvent(c fiber.Ctx, perm string) (models.Event, error) {
	id, err := pathID(c, "event")
	if err != nil {
		return models.Event{}, err
	}
	return h.authorizeEventID(c, id, perm)
}

// authorizeEventID is authorizeEvent for an event id taken from elsewhere.
func (h *EventHandler) authorizeEventID(c fiber.Ctx, id uuid.UUID, perm string) (models.Event, error) {
	// Refuse an anonymous caller before touching the repository.
	if _, err := callerAccess(c); err != nil {
		return models.Event{}, err
	}
	return authorizeEventIn(c, h.repo(), id, perm)
}

// authorizeEventIn loads event id and checks the caller holds perm in it; it
// serves handlers outside EventHandler.
func authorizeEventIn(c fiber.Ctx, repo *repositories.EventRepository, id uuid.UUID, perm string) (models.Event, error) {
	access, err := callerAccess(c)
	if err != nil {
		return models.Event{}, err
	}
	e, err := repo.Managed(c.Context(), access.UserID, id, seesAllEvents(access))
	if err != nil {
		return e, err
	}
	e.StaffRole = e.Role
	if !canInEvent(access, e.StaffRole, perm) {
		return e, apperr.ErrForbidden
	}
	showAsManager(&e, access)
	return e, nil
}

// eventAllows checks one more permission on an event authorizeEvent loaded.
func eventAllows(c fiber.Ctx, e models.Event, perm string) bool {
	access, err := callerAccess(c)
	return err == nil && canInEvent(access, e.StaffRole, perm)
}

// showAsManager keeps the web app's view of a user who reaches every event:
// it reads role "manager" as "may open the management pages". The server
// never authorizes on this value.
func showAsManager(e *models.Event, access permission.Access) {
	if seesAllEvents(access) {
		e.Role = permission.EventRoleManager
	}
}
