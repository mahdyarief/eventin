package storefront

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestPreviewTokenRoundTripAndExpiry(t *testing.T) {
	const secret = "test-app-secret-for-storefront-preview"
	base := time.Date(2027, 1, 2, 10, 0, 0, 123456789, time.UTC)
	expires := base.Add(PreviewTokenTTL)

	for _, rev := range []int{0, 1, 8, 42} {
		tok := NewPreviewToken(secret, rev, expires)
		if tok == "" {
			t.Fatalf("rev %d: expected non-empty token", rev)
		}
		if strings.Count(tok, ".") != 1 {
			t.Fatalf("rev %d: expected exactly one separator dot in %q", rev, tok)
		}

		// Valid before expiry, including one nanosecond before.
		for _, at := range []time.Time{base, expires.Add(-time.Nanosecond)} {
			got, err := ParsePreviewToken(secret, tok, at)
			if err != nil {
				t.Fatalf("rev %d at %v: unexpected error: %v", rev, at, err)
			}
			if got != rev {
				t.Fatalf("rev %d at %v: got %d, want %d", rev, at, got, rev)
			}
		}

		// Expired exactly at expiry and after.
		for _, at := range []time.Time{expires, expires.Add(time.Nanosecond), expires.Add(time.Minute)} {
			if _, err := ParsePreviewToken(secret, tok, at); !errors.Is(err, ErrInvalidPreviewToken) {
				t.Fatalf("rev %d at %v: got err=%v, want ErrInvalidPreviewToken", rev, at, err)
			}
		}
	}
}

func TestPreviewTokenRejectsEverySingleCharTamper(t *testing.T) {
	const secret = "test-app-secret-for-storefront-preview"
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	tok := NewPreviewToken(secret, 8, now.Add(PreviewTokenTTL))
	if tok == "" {
		t.Fatal("expected non-empty token")
	}

	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	for i := range len(tok) {
		if tok[i] == '.' {
			continue
		}
		replacement := byte('A')
		if tok[i] == replacement {
			replacement = byte('B')
		}
		if !strings.ContainsRune(alphabet, rune(replacement)) {
			t.Fatalf("invalid replacement %q", replacement)
		}
		tampered := []byte(tok)
		tampered[i] = replacement
		if _, err := ParsePreviewToken(secret, string(tampered), now); !errors.Is(err, ErrInvalidPreviewToken) {
			t.Fatalf("tampering index %d (%q -> %q) unexpectedly succeeded: err=%v", i, tok[i], replacement, err)
		}
	}
}

func TestPreviewTokenRejectsInvalidInputsAndSecrets(t *testing.T) {
	const secret = "secret-alpha"
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	exp := now.Add(PreviewTokenTTL)
	valid := NewPreviewToken(secret, 8, exp)

	if tok := NewPreviewToken("", 8, exp); tok != "" {
		t.Fatalf("empty secret produced token %q", tok)
	}
	if tok := NewPreviewToken("   ", 8, exp); tok != "" {
		t.Fatalf("blank secret produced token %q", tok)
	}
	if tok := NewPreviewToken(secret, -1, exp); tok != "" {
		t.Fatalf("negative revision produced token %q", tok)
	}

	cases := []struct {
		name   string
		secret string
		token  string
	}{
		{"different secret", "secret-beta", valid},
		{"trailing whitespace secret", secret + " ", valid},
		{"empty secret", "", valid},
		{"empty token", secret, ""},
		{"missing dot", secret, strings.ReplaceAll(valid, ".", "")},
		{"extra dot", secret, valid + ".extra"},
		{"truncated payload", secret, valid[:10]},
		{"truncated signature", secret, valid[:len(valid)-1]},
		{"leading space", secret, " " + valid},
		{"trailing space", secret, valid + " "},
		{"trailing newline", secret, valid + "\n"},
		{"embedded newline", secret, valid[:10] + "\n" + valid[10:]},
		{"trailing carriage return", secret, valid + "\r"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParsePreviewToken(tc.secret, tc.token, now); !errors.Is(err, ErrInvalidPreviewToken) {
				t.Fatalf("got err=%v, want ErrInvalidPreviewToken", err)
			}
		})
	}
}

func TestPreviewTokenUsesDedicatedHKDFLabel(t *testing.T) {
	const secret = "shared-app-secret"
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	valid := NewPreviewToken(secret, 3, now.Add(PreviewTokenTTL))
	encodedPayload, _, _ := strings.Cut(valid, ".")
	payload, err := base64.RawURLEncoding.Strict().DecodeString(encodedPayload)
	if err != nil {
		t.Fatal(err)
	}

	// Signing the same payload with ticketcrypto's HKDF label must fail.
	wrongKey, err := hkdf.Key(sha256.New, []byte(secret), nil, "eventin:ticket-credentials:v1", previewKeySize)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, wrongKey)
	mac.Write(payload)
	forged := encodedPayload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if _, err := ParsePreviewToken(secret, forged, now); !errors.Is(err, ErrInvalidPreviewToken) {
		t.Fatalf("token signed with wrong HKDF label was accepted: err=%v", err)
	}
}
