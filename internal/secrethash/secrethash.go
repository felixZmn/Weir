package secrethash

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/argon2"
)

const (
	argonTime    = 1
	argonMemory  = 64 * 1024
	argonThreads = 4
	argonKeyLen  = 32
	saltLen      = 16
)

// Hash returns an argon2id hash blob (salt || key) for storage.
func Hash(secret string) ([]byte, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	key := argon2.IDKey([]byte(secret), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	out := make([]byte, 0, saltLen+len(key))
	out = append(out, salt...)
	out = append(out, key...)
	return out, nil
}

// Verify checks plaintext against a stored hash blob.
func Verify(secret string, hash []byte) bool {
	if len(hash) < saltLen+argonKeyLen {
		return false
	}
	salt := hash[:saltLen]
	want := hash[saltLen:]
	got := argon2.IDKey([]byte(secret), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return subtle.ConstantTimeCompare(want, got) == 1
}

// Random returns a URL-safe random string of nBytes entropy.
func Random(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// RandomHex returns a lowercase hex string of nBytes entropy (2*nBytes chars).
// Google Reader / FreshRSS-oriented clients often expect hex Auth material.
func RandomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Prefix returns a short public prefix for lookup (min 8 runes).
func Prefix(s string) string {
	if len(s) <= 8 {
		return s
	}
	return s[:8]
}

// RandomEditToken returns a 57-character edit token.
func RandomEditToken() (string, error) {
	s, err := Random(40)
	if err != nil {
		return "", err
	}
	const want = 57
	if len(s) >= want {
		return s[:want], nil
	}
	pad := make([]byte, want-len(s))
	for i := range pad {
		pad[i] = 'Z'
	}
	return s + string(pad), nil
}

// MustHash panics on RNG failure (tests only).
func MustHash(secret string) []byte {
	h, err := Hash(secret)
	if err != nil {
		panic(fmt.Sprintf("hash: %v", err))
	}
	return h
}
