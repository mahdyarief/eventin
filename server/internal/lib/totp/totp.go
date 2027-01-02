// Package totp implements RFC 6238 time-based one-time passwords
// (HMAC-SHA1, 30-second step, 6 digits) for the rolling ticket QR.
package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

const (
	// Step is the RFC 6238 time step.
	Step = 30 * time.Second
	// Digits is the code length.
	Digits = 6
	// Skew is how many steps before or after now a code is still accepted,
	// absorbing clock drift between the attendee's phone and the server.
	Skew = 1

	secretBytes = 20 // RFC 4226 recommends 160-bit secrets for HMAC-SHA1.
	payloadSep  = "."
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewSecret returns a random base32 secret.
func NewSecret() (string, error) {
	raw := make([]byte, secretBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("totp: generate secret: %w", err)
	}
	return b32.EncodeToString(raw), nil
}

// Code returns the code for the step containing t.
func Code(secret string, t time.Time) (string, error) {
	key, err := b32.DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil {
		return "", fmt.Errorf("totp: decode secret: %w", err)
	}
	return hotp(key, counter(t)), nil
}

// Verify reports whether code matches t within ±Skew steps.
func Verify(secret, code string, t time.Time) bool {
	key, err := b32.DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil || len(code) != Digits {
		return false
	}
	now := counter(t)
	for d := -Skew; d <= Skew; d++ {
		if subtle.ConstantTimeCompare([]byte(hotp(key, uint64(int64(now)+int64(d)))), []byte(code)) == 1 {
			return true
		}
	}
	return false
}

// ExpiresIn is the time left before the code for t rolls over.
func ExpiresIn(t time.Time) time.Duration {
	rem := t.UnixNano() % int64(Step)
	if rem < 0 {
		rem += int64(Step)
	}
	return Step - time.Duration(rem)
}

// ExpiresInSeconds returns whole seconds left before the code for t rolls over,
// rounded up so a live code always reports between 1 and Step/time.Second.
func ExpiresInSeconds(t time.Time) int {
	return int((ExpiresIn(t) + time.Second - 1) / time.Second)
}

// Payload is what the rolling QR encodes: the ticket token and the current code.
func Payload(token, code string) string { return token + payloadSep + code }

// ParsePayload splits a rolling QR payload; ok is false when it is malformed.
// The token is base64url, which never contains the separator.
func ParsePayload(payload string) (token, code string, ok bool) {
	token, code, ok = strings.Cut(strings.TrimSpace(payload), payloadSep)
	return token, code, ok && token != "" && len(code) == Digits
}

func counter(t time.Time) uint64 { return uint64(t.Unix() / int64(Step/time.Second)) }

// hotp is RFC 4226 HOTP with dynamic truncation.
func hotp(key []byte, counter uint64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", Digits, value%1_000_000)
}
