/** POST /me/delete-account anonymizes the caller; the typed email must match the account. */
export interface DeleteAccountDto {
  confirm_email: string
}
