package dtos

import (
	"github.com/google/uuid"

	"eventin/internal/lib/validator"
)

const (
	uuidPattern    = `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`
	roleKeyPattern = `^[a-z][a-z0-9_]{1,39}$` // mirrors the roles.key CHECK
	maxRoleNameLen = 100
	maxRoleDescLen = 500
)

// AdminUserQuery filters the access-management user list. Page starts at 1.
type AdminUserQuery struct {
	Q      string `query:"q"`
	Role   string `query:"role"`
	Status string `query:"status"`
	Page   int    `query:"page"`
}

func (dto AdminUserQuery) Validate(v *validator.MapValidator) {
	v.Field("q").String().MaxLen(maxSearchLen)
	v.Field("role").Regex(roleKeyPattern)
	v.Field("status").Regex(`^(active|disabled)$`)
	v.Field("page").Regex(`^[1-9]\d{0,5}$`)
}

// AdminUserPatch changes a user's role and/or disabled state.
type AdminUserPatch struct {
	RoleID   *uuid.UUID `json:"role_id"`
	Disabled *bool      `json:"disabled"`
}

func (dto AdminUserPatch) Validate(v *validator.MapValidator) {
	v.Field("role_id").Regex(uuidPattern)
}

// RoleCreateBody creates a custom role with an optional initial matrix.
type RoleCreateBody struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	Permissions []string `json:"permissions"`
}

func (dto RoleCreateBody) Validate(v *validator.MapValidator) {
	v.Field("key").Required().Regex(roleKeyPattern)
	v.Field("name").Required().String().MaxLen(maxRoleNameLen)
	v.Field("description").String().MaxLen(maxRoleDescLen)
}

// RolePatchBody changes a role's key, name or description; absent or empty
// fields stay as they are.
type RolePatchBody struct {
	Key         *string `json:"key"`
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

func (dto RolePatchBody) Validate(v *validator.MapValidator) {
	v.Field("key").Regex(roleKeyPattern)
	v.Field("name").String().MaxLen(maxRoleNameLen)
	v.Field("description").String().MaxLen(maxRoleDescLen)
}

// RolePermissionsBody replaces a role's matrix; an empty list clears it.
type RolePermissionsBody struct {
	Permissions []string `json:"permissions"`
}

func (dto RolePermissionsBody) Validate(v *validator.MapValidator) {
	v.Field("permissions").Required()
}

// AccessAuditQuery filters the audit log; Cursor is the last id seen.
type AccessAuditQuery struct {
	Target string `query:"target"`
	Actor  string `query:"actor"`
	Cursor string `query:"cursor"`
}

func (dto AccessAuditQuery) Validate(v *validator.MapValidator) {
	v.Field("target").Regex(uuidPattern)
	v.Field("actor").Regex(uuidPattern)
	v.Field("cursor").Regex(uuidPattern)
}
