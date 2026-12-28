package dtos

import (
	"net/mail"
	"strings"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/validator"
)

// Password bounds of a temporary password; they match the email-password
// plugin, which would otherwise refuse the sign-in.
const (
	MinUserPasswordLen = 8
	MaxUserPasswordLen = 128
	maxUserNameLen     = 100
	maxUserEmailLen    = 254
)

// AdminUserCreate creates a signed-up, verified account with a temporary
// password and a role.
type AdminUserCreate struct {
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Password string    `json:"password"`
	RoleID   uuid.UUID `json:"role_id"`
}

func (dto AdminUserCreate) Validate(v *validator.MapValidator) {
	v.Field("name").Required().String().MaxLen(maxUserNameLen)
	v.Field("email").Required().String().MaxLen(maxUserEmailLen)
	v.Field("password").Required().String()
	v.Field("role_id").Required().Regex(uuidPattern)
}

// Normalize trims the name and email and applies the rules the map
// validator cannot express: a plain email address and the password length
// in bytes, as Authula counts it.
func (dto *AdminUserCreate) Normalize() error {
	dto.Name = strings.TrimSpace(dto.Name)
	dto.Email = strings.TrimSpace(dto.Email)
	if dto.Name == "" {
		return apperr.New(apperr.KindBadRequest, "Nama wajib diisi.")
	}
	if addr, err := mail.ParseAddress(dto.Email); err != nil || addr.Address != dto.Email {
		return apperr.New(apperr.KindBadRequest, "Email tidak valid.")
	}
	if len(dto.Password) < MinUserPasswordLen || len(dto.Password) > MaxUserPasswordLen {
		return apperr.New(apperr.KindBadRequest, "Password harus %d sampai %d karakter.", MinUserPasswordLen, MaxUserPasswordLen)
	}
	return nil
}
