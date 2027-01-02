package lib

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/lib/permission"
)

func ContextGetUID(c fiber.Ctx) (uuid.UUID, error) {
	uid := fiber.Locals[uuid.UUID](c, "uid")
	if uid == uuid.Nil {
		return uuid.Nil, errors.New("can't find get context auth, please check your authorization")
	}
	return uid, nil
}

func ContextSetUID(c fiber.Ctx, uid uuid.UUID) {
	fiber.Locals[uuid.UUID](c, "uid", uid)
}

func ContextParamUUID(c fiber.Ctx, key string) (uuid.UUID, error) {
	str := c.Params(key)
	return uuid.Parse(str)
}

// ContextSetAccess stores the signed-in user's global access for the request.
func ContextSetAccess(c fiber.Ctx, a permission.Access) {
	fiber.Locals[permission.Access](c, "access", a)
}

// ContextGetAccess returns the access stored by ContextSetAccess; ok is false
// when none was stored for this request.
func ContextGetAccess(c fiber.Ctx) (permission.Access, bool) {
	a := fiber.Locals[permission.Access](c, "access")
	return a, a.UserID != uuid.Nil
}

// ContextSetAPIKeyID stores the authenticated API key's id for the request.
func ContextSetAPIKeyID(c fiber.Ctx, id uuid.UUID) {
	fiber.Locals[uuid.UUID](c, "api_key_id", id)
}

// ContextGetAPIKeyID returns the API key id stored by ContextSetAPIKeyID; ok is
// false when the request was not authenticated with an API key.
func ContextGetAPIKeyID(c fiber.Ctx) (uuid.UUID, bool) {
	id := fiber.Locals[uuid.UUID](c, "api_key_id")
	return id, id != uuid.Nil
}
