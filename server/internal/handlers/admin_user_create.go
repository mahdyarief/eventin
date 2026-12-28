package handlers

import (
	"context"

	authulamodels "github.com/Authula/authula/models"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

var errEmailTaken = apperr.New(apperr.KindConflict, "Email sudah terdaftar.")

// CreateUser answers POST /admin/users {name, email, password, role_id}: an
// account the user signs in to with a temporary password. The password goes
// to Authula only; it is never stored here, logged or audited.
func (h *adminAccessHandler) CreateUser(c fiber.Ctx) error {
	var body dtos.AdminUserCreate
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	if err := body.Normalize(); err != nil {
		return err
	}
	access, meta, err := actor(c)
	if err != nil {
		return err
	}
	ctx := c.Context()
	if err := h.repo().CheckAssignableRole(ctx, access, body.RoleID); err != nil {
		return err
	}

	uid, err := h.createAccount(ctx, body)
	if err != nil {
		return err
	}
	// The Authula hook mirrors too but only logs a failure; the role needs the row.
	err = h.app.Repositories.User.Upsert(ctx, models.User{Base: models.Base{ID: uid}, Name: body.Name, Email: body.Email})
	if err == nil {
		err = h.repo().AssignNewUser(ctx, access, meta, uid, body.Name, body.Email, body.RoleID)
	}
	if err != nil {
		h.dropAccount(ctx, uid.String(), lib.RequestID(c))
		return err
	}
	return dtos.Created(c, fiber.Map{"id": uid}, "user created")
}

// createAccount creates a verified Authula user with an email-password
// account, the way SuperUserSeeder does: the admin vouches for the address,
// and password sign-in refuses unverified users.
func (h *adminAccessHandler) createAccount(ctx context.Context, body dtos.AdminUserCreate) (uuid.UUID, error) {
	if h.app.Auth == nil {
		return uuid.Nil, apperr.ErrInternal
	}
	auth := h.app.Auth.CoreServices()
	existing, err := auth.UserService.GetByEmail(ctx, body.Email)
	if err != nil {
		return uuid.Nil, err
	}
	if existing != nil {
		return uuid.Nil, errEmailTaken
	}
	hash, err := auth.PasswordService.Hash(body.Password)
	if err != nil {
		return uuid.Nil, err
	}
	user, err := auth.UserService.Create(ctx, body.Name, body.Email, true, nil, nil)
	if err != nil {
		return uuid.Nil, err
	}
	uid, err := uuid.Parse(user.ID)
	if err == nil {
		_, err = auth.AccountService.Create(ctx, user.ID, user.Email, authulamodels.AuthProviderEmail.String(), &hash)
	}
	if err != nil {
		h.dropAccount(ctx, user.ID, "")
		return uuid.Nil, err
	}
	return uid, nil
}

// dropAccount undoes a half-done creation, so the account never signs in
// without its password or with the default role.
func (h *adminAccessHandler) dropAccount(ctx context.Context, id, requestID string) {
	if err := h.app.Auth.CoreServices().UserService.Delete(ctx, id); err != nil {
		h.app.Logger.Error("drop half-created user", "user_id", id, "request_id", requestID, "err", err)
	}
}
