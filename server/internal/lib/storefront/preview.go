package storefront

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"time"
)

const (
	// PreviewTokenTTL is how long a generated storefront preview link stays valid.
	PreviewTokenTTL = 30 * time.Minute

	previewHKDFInfo    = "eventin:storefront-preview:v1"
	previewKeySize     = 32
	previewPayloadSize = 20 // uint64 revision + int64 unix seconds + uint32 unix nanoseconds
)

// ErrInvalidPreviewToken is returned for every malformed, tampered, expired,
// or wrong-secret preview token.
var ErrInvalidPreviewToken = errors.New("Tautan pratinjau tidak berlaku lagi.")

// NewPreviewToken signs a revision number and exact expiry instant with an
// HMAC-SHA256 key derived from secret via HKDF. It returns "" when secret is
// blank or revision is negative.
func NewPreviewToken(secret string, revision int, expires time.Time) string {
	if strings.TrimSpace(secret) == "" || revision < 0 {
		return ""
	}
	key, err := derivePreviewKey(secret)
	if err != nil {
		return ""
	}
	exp := expires.UTC()
	var payload [previewPayloadSize]byte
	binary.BigEndian.PutUint64(payload[0:8], uint64(revision))
	binary.BigEndian.PutUint64(payload[8:16], uint64(exp.Unix()))
	binary.BigEndian.PutUint32(payload[16:20], uint32(exp.Nanosecond()))

	mac := computePreviewMAC(key, payload[:])
	return base64.RawURLEncoding.EncodeToString(payload[:]) + "." + base64.RawURLEncoding.EncodeToString(mac)
}

// ParsePreviewToken verifies token against secret using constant-time HMAC
// comparison and rejects tokens at or after their expiry instant.
func ParsePreviewToken(secret, token string, now time.Time) (int, error) {
	if strings.TrimSpace(secret) == "" || token == "" || strings.ContainsAny(token, "\r\n") {
		return 0, ErrInvalidPreviewToken
	}
	encodedPayload, encodedMAC, ok := strings.Cut(token, ".")
	if !ok || strings.Contains(encodedMAC, ".") {
		return 0, ErrInvalidPreviewToken
	}
	payload, err := base64.RawURLEncoding.Strict().DecodeString(encodedPayload)
	if err != nil || len(payload) != previewPayloadSize {
		return 0, ErrInvalidPreviewToken
	}
	sig, err := base64.RawURLEncoding.Strict().DecodeString(encodedMAC)
	if err != nil || len(sig) != sha256.Size {
		return 0, ErrInvalidPreviewToken
	}
	key, err := derivePreviewKey(secret)
	if err != nil {
		return 0, ErrInvalidPreviewToken
	}
	if !hmac.Equal(sig, computePreviewMAC(key, payload)) {
		return 0, ErrInvalidPreviewToken
	}

	rawRevision := binary.BigEndian.Uint64(payload[0:8])
	if rawRevision > math.MaxInt {
		return 0, ErrInvalidPreviewToken
	}
	unixSec := int64(binary.BigEndian.Uint64(payload[8:16]))
	unixNsec := binary.BigEndian.Uint32(payload[16:20])
	if unixNsec >= 1_000_000_000 {
		return 0, ErrInvalidPreviewToken
	}
	expires := time.Unix(unixSec, int64(unixNsec)).UTC()
	if !now.UTC().Before(expires) {
		return 0, ErrInvalidPreviewToken
	}
	return int(rawRevision), nil
}

func derivePreviewKey(secret string) ([]byte, error) {
	return hkdf.Key(sha256.New, []byte(secret), nil, previewHKDFInfo, previewKeySize)
}

func computePreviewMAC(key, payload []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(payload)
	return mac.Sum(nil)
}
