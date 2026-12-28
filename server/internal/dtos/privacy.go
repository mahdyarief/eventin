package dtos

import "eventin/internal/lib/validator"

// DeleteAccountRequest confirms a self-service account deletion: the user
// retypes the account's email so a stray click cannot erase it.
type DeleteAccountRequest struct {
	ConfirmEmail string `json:"confirm_email"`
}

func (dto DeleteAccountRequest) Validate(v *validator.MapValidator) {
	v.Field("confirm_email").Required().String().MaxLen(maxUserEmailLen)
}
