package ticketcrypto

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

func TestRoundtripAndVersionPrefix(t *testing.T) {
	key := bytes.Repeat([]byte{0x42}, 32)
	c, err := New(key)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	inputs := []string{
		"tok_abcdefghijklmnopqrstuvwxyz012345",
		"ABCD1234EFGH",
		"token-dengan-karakter-unicode-✓",
	}
	for _, in := range inputs {
		enc1, err := c.Encrypt(in)
		if err != nil {
			t.Fatalf("Encrypt(%q): %v", in, err)
		}
		if !strings.HasPrefix(enc1, Prefix) {
			t.Fatalf("expected prefix %q, got %q", Prefix, enc1)
		}
		if strings.Contains(enc1, in) {
			t.Fatalf("ciphertext must not contain plaintext %q", in)
		}

		// Fresh random nonce per call must yield distinct ciphertexts.
		enc2, err := c.Encrypt(in)
		if err != nil {
			t.Fatalf("second Encrypt(%q): %v", in, err)
		}
		if enc1 == enc2 {
			t.Fatalf("expected distinct ciphertexts for repeated encryption")
		}

		got, err := c.Decrypt(enc1)
		if err != nil {
			t.Fatalf("Decrypt(%q): %v", in, err)
		}
		if got != in {
			t.Fatalf("roundtrip mismatch: got %q, want %q", got, in)
		}
	}
}

func TestEmptyValues(t *testing.T) {
	c, err := DeriveFromSecret("super-secret-for-empty-test-123456")
	if err != nil {
		t.Fatalf("DeriveFromSecret: %v", err)
	}
	if enc, err := c.Encrypt(""); err != nil || enc != "" {
		t.Fatalf("Encrypt empty: got (%q, %v), want (\"\", nil)", enc, err)
	}
	if dec, err := c.Decrypt(""); err != nil || dec != "" {
		t.Fatalf("Decrypt empty: got (%q, %v), want (\"\", nil)", dec, err)
	}
}

func TestBackwardCompatPlaintext(t *testing.T) {
	c, err := DeriveFromSecret("super-secret-for-compat-test-123456")
	if err != nil {
		t.Fatalf("DeriveFromSecret: %v", err)
	}
	legacy := []string{
		"LEGACYTOKEN1234567890",
		"KODE-LAMA-99",
		"enc:v0:not-v1-prefix",
	}
	for _, in := range legacy {
		got, err := c.Decrypt(in)
		if err != nil {
			t.Fatalf("Decrypt legacy %q: %v", in, err)
		}
		if got != in {
			t.Fatalf("legacy plaintext altered: got %q, want %q", got, in)
		}
	}
}

func TestTamperRejection(t *testing.T) {
	c1, err := DeriveFromSecret("key-one-abcdefghijklmnopqrstuvwxyz")
	if err != nil {
		t.Fatalf("DeriveFromSecret c1: %v", err)
	}
	c2, err := DeriveFromSecret("key-two-abcdefghijklmnopqrstuvwxyz")
	if err != nil {
		t.Fatalf("DeriveFromSecret c2: %v", err)
	}

	enc, err := c1.Encrypt("sensitive-qr-token")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	// Wrong key must fail authentication.
	if _, err := c2.Decrypt(enc); !errors.Is(err, ErrCiphertextInvalid) {
		t.Fatalf("wrong key: expected ErrCiphertextInvalid, got %v", err)
	}

	// Flip a byte inside the decoded ciphertext payload.
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(enc, Prefix))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	raw[len(raw)-1] ^= 0x01
	tampered := Prefix + base64.StdEncoding.EncodeToString(raw)
	if _, err := c1.Decrypt(tampered); !errors.Is(err, ErrCiphertextInvalid) {
		t.Fatalf("tampered tag: expected ErrCiphertextInvalid, got %v", err)
	}

	// Flip a byte in the nonce.
	rawNonce := append([]byte(nil), raw...)
	rawNonce[len(rawNonce)-1] ^= 0x01
	rawNonce[0] ^= 0x80
	tamperedNonce := Prefix + base64.StdEncoding.EncodeToString(rawNonce)
	if _, err := c1.Decrypt(tamperedNonce); !errors.Is(err, ErrCiphertextInvalid) {
		t.Fatalf("tampered nonce: expected ErrCiphertextInvalid, got %v", err)
	}

	// Malformed base64 and truncated payload must fail.
	for _, bad := range []string{Prefix + "!!!invalid-base64!!!", Prefix + base64.StdEncoding.EncodeToString([]byte("short"))} {
		if _, err := c1.Decrypt(bad); !errors.Is(err, ErrCiphertextInvalid) {
			t.Fatalf("bad input %q: expected ErrCiphertextInvalid, got %v", bad, err)
		}
	}
}

func TestKeyResolutionAndEnv(t *testing.T) {
	rawKey := bytes.Repeat([]byte{0x11}, 32)
	hexKey := hex.EncodeToString(rawKey)
	b64Key := base64.StdEncoding.EncodeToString(rawKey)

	cHex, err := NewFromStrings(hexKey, "")
	if err != nil {
		t.Fatalf("NewFromStrings hex: %v", err)
	}
	cB64, err := NewFromStrings(b64Key, "")
	if err != nil {
		t.Fatalf("NewFromStrings base64: %v", err)
	}

	enc, err := cHex.Encrypt("same-raw-key")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if got, err := cB64.Decrypt(enc); err != nil || got != "same-raw-key" {
		t.Fatalf("hex/base64 key equivalence failed: got (%q, %v)", got, err)
	}

	if _, err := New([]byte("too-short")); !errors.Is(err, ErrInvalidKeySize) {
		t.Fatalf("expected ErrInvalidKeySize, got %v", err)
	}
	if _, err := NewFromStrings("", ""); !errors.Is(err, ErrMissingKey) {
		t.Fatalf("expected ErrMissingKey, got %v", err)
	}

	// NewFromEnv prefers TICKET_ENCRYPTION_KEY over AUTH_SECRET.
	t.Setenv("TICKET_ENCRYPTION_KEY", b64Key)
	t.Setenv("AUTH_SECRET", "fallback-auth-secret")
	cEnv, err := NewFromEnv()
	if err != nil {
		t.Fatalf("NewFromEnv explicit: %v", err)
	}
	if got, err := cEnv.Decrypt(enc); err != nil || got != "same-raw-key" {
		t.Fatalf("expected TICKET_ENCRYPTION_KEY to win over AUTH_SECRET: got (%q, %v)", got, err)
	}

	// Falls back to AUTH_SECRET when TICKET_ENCRYPTION_KEY is unset.
	t.Setenv("TICKET_ENCRYPTION_KEY", "")
	t.Setenv("AUTH_SECRET", "my-auth-secret-fallback")
	cFallback, err := NewFromEnv()
	if err != nil {
		t.Fatalf("NewFromEnv fallback: %v", err)
	}
	cDerived, err := DeriveFromSecret("my-auth-secret-fallback")
	if err != nil {
		t.Fatalf("DeriveFromSecret: %v", err)
	}
	encFB, err := cFallback.Encrypt("derived-token")
	if err != nil {
		t.Fatalf("Encrypt fallback: %v", err)
	}
	if got, err := cDerived.Decrypt(encFB); err != nil || got != "derived-token" {
		t.Fatalf("expected HKDF derivation from AUTH_SECRET: got (%q, %v)", got, err)
	}
}
