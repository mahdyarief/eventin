// Package apikey mints and hashes integration API keys. A raw key is shown to
// the admin once; only its SHA-256 hash is stored and looked up.
package apikey

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

const (
	// Prefix marks every raw key so leaked keys are easy to scan for.
	Prefix = "evk_"
	// displayLen is how much of the raw key is kept to recognise it in a list.
	displayLen  = len(Prefix) + 8
	secretBytes = 32
)

// Generated is a freshly minted key: Raw goes to the caller once, the rest is stored.
type Generated struct {
	Raw    string
	Prefix string
	Hash   string
}

// Generate mints a new random key.
func Generate() (Generated, error) {
	buf := make([]byte, secretBytes)
	if _, err := rand.Read(buf); err != nil {
		return Generated{}, err
	}
	raw := Prefix + base64.RawURLEncoding.EncodeToString(buf)
	return Generated{Raw: raw, Prefix: raw[:displayLen], Hash: Hash(raw)}, nil
}

// Hash returns the hex SHA-256 of a raw key, the value stored in api_keys.key_hash.
func Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// WellFormed reports whether raw looks like a key this package minted, so
// garbage headers are rejected without a database lookup.
func WellFormed(raw string) bool {
	return strings.HasPrefix(raw, Prefix) && len(raw) == len(Prefix)+base64.RawURLEncoding.EncodedLen(secretBytes)
}
