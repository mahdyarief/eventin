package repositories

import (
	"fmt"
	"strings"

	"eventin/internal/lib/ticketcrypto"
)

// encryptTicketCreds encrypts ticket token and manual code for storage in the tickets table.
func (r *EventRepository) encryptTicketCreds(token, code string) (string, string, error) {
	if r.ticketCipher == nil {
		return "", "", ticketcrypto.ErrMissingKey
	}
	encToken, err := r.ticketCipher.Encrypt(token)
	if err != nil {
		return "", "", fmt.Errorf("encrypt ticket token: %w", err)
	}
	encCode, err := r.ticketCipher.Encrypt(code)
	if err != nil {
		return "", "", fmt.Errorf("encrypt ticket code: %w", err)
	}
	return encToken, encCode, nil
}

// decryptTicketField decrypts a stored ticket token or code.
// Legacy plaintext values without the "enc:v1:" prefix are returned unchanged.
func (r *EventRepository) decryptTicketField(stored string) (string, error) {
	trimmed := strings.TrimSpace(stored)
	if trimmed == "" {
		return "", nil
	}
	if !strings.HasPrefix(trimmed, ticketcrypto.Prefix) {
		return trimmed, nil
	}
	if r.ticketCipher == nil {
		return "", ticketcrypto.ErrMissingKey
	}
	plain, err := r.ticketCipher.Decrypt(trimmed)
	if err != nil {
		return "", fmt.Errorf("decrypt ticket credential: %w", err)
	}
	return strings.TrimSpace(plain), nil
}
