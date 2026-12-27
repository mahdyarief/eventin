package ticketcrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	// Prefix identifies values encrypted with AES-256-GCM version 1.
	Prefix = "enc:v1:"

	keySize  = 32 // AES-256
	hkdfInfo = "eventin:ticket-credentials:v1"

	envEncryptionKey = "TICKET_ENCRYPTION_KEY"
	envAuthSecret    = "AUTH_SECRET"
	envAppSecret     = "APP_SECRET"
)

var (
	// ErrMissingKey is returned when no encryption key or fallback secret is configured.
	ErrMissingKey = errors.New("ticketcrypto: missing encryption key")
	// ErrInvalidKeySize is returned when a raw key is not 32 bytes.
	ErrInvalidKeySize = errors.New("ticketcrypto: key must be 32 bytes for AES-256")
	// ErrCiphertextInvalid is returned when an encrypted value is malformed or fails authentication.
	ErrCiphertextInvalid = errors.New("ticketcrypto: invalid or tampered ciphertext")
)

// Cipher encrypts and decrypts ticket credentials at rest using AES-256-GCM.
type Cipher struct {
	aead cipher.AEAD
}

// New builds a Cipher from a raw 32-byte AES-256 key.
func New(key []byte) (*Cipher, error) {
	if len(key) != keySize {
		return nil, ErrInvalidKeySize
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("ticketcrypto: init aes: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("ticketcrypto: init gcm: %w", err)
	}
	return &Cipher{aead: aead}, nil
}

// DeriveFromSecret derives a 32-byte AES-256 key from a secret using HKDF-SHA256.
func DeriveFromSecret(secret string) (*Cipher, error) {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return nil, ErrMissingKey
	}
	key, err := hkdf.Key(sha256.New, []byte(secret), nil, hkdfInfo, keySize)
	if err != nil {
		return nil, fmt.Errorf("ticketcrypto: hkdf derive: %w", err)
	}
	return New(key)
}

// ParseKey decodes an explicit key string as 64-char hex or base64 (32 bytes).
// Non-encoded passphrases are derived into a 32-byte key via HKDF-SHA256.
func ParseKey(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, ErrMissingKey
	}
	if len(raw) == keySize*2 {
		if b, err := hex.DecodeString(raw); err == nil && len(b) == keySize {
			return b, nil
		}
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if b, err := enc.DecodeString(raw); err == nil && len(b) == keySize {
			return b, nil
		}
	}
	return hkdf.Key(sha256.New, []byte(raw), nil, hkdfInfo, keySize)
}

// NewFromStrings builds a Cipher from explicitKey (TICKET_ENCRYPTION_KEY) when set,
// otherwise deriving a key from fallbackSecret (AUTH_SECRET / APP_SECRET) via HKDF-SHA256.
func NewFromStrings(explicitKey, fallbackSecret string) (*Cipher, error) {
	if strings.TrimSpace(explicitKey) != "" {
		key, err := ParseKey(explicitKey)
		if err != nil {
			return nil, err
		}
		return New(key)
	}
	return DeriveFromSecret(fallbackSecret)
}

// NewFromEnv builds a Cipher using TICKET_ENCRYPTION_KEY, falling back to
// AUTH_SECRET and then APP_SECRET via HKDF-SHA256 derivation.
func NewFromEnv() (*Cipher, error) {
	explicit := os.Getenv(envEncryptionKey)
	fallback := os.Getenv(envAuthSecret)
	if strings.TrimSpace(fallback) == "" {
		fallback = os.Getenv(envAppSecret)
	}
	return NewFromStrings(explicit, fallback)
}

// Encrypt encrypts plaintext into the versioned "enc:v1:<base64>" format.
// Empty strings are returned unchanged so legacy NULL/empty columns remain empty.
func (c *Cipher) Encrypt(plaintext string) (string, error) {
	if c == nil || c.aead == nil {
		return "", ErrMissingKey
	}
	if plaintext == "" {
		return "", nil
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("ticketcrypto: generate nonce: %w", err)
	}
	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return Prefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt decrypts a versioned "enc:v1:<base64>" value.
// Legacy values without the version prefix are returned as-is for backward compatibility.
func (c *Cipher) Decrypt(stored string) (string, error) {
	if stored == "" {
		return "", nil
	}
	if !strings.HasPrefix(stored, Prefix) {
		return stored, nil
	}
	if c == nil || c.aead == nil {
		return "", ErrMissingKey
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, Prefix))
	if err != nil {
		return "", fmt.Errorf("%w: base64 decode: %v", ErrCiphertextInvalid, err)
	}
	nonceSize := c.aead.NonceSize()
	if len(raw) < nonceSize+c.aead.Overhead() {
		return "", fmt.Errorf("%w: payload too short", ErrCiphertextInvalid)
	}
	nonce, ciphertext := raw[:nonceSize], raw[nonceSize:]
	plain, err := c.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("%w: authentication failed", ErrCiphertextInvalid)
	}
	return string(plain), nil
}
