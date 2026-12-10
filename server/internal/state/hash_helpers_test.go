package state

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
)

// passwordMatches compares a password to a stored hash and fails the test if
// the comparison itself could not run.
func passwordMatches(t *testing.T, password crypt.Key, hash crypt.Hash) bool {
	t.Helper()
	match, err := crypt.CompareToHash(password, hash)
	if err != nil {
		t.Fatalf("comparing password: %v", err)
	}
	return match
}

// legacyFingerprintHash makes a fingerprint hash the way versions before the
// HMAC scheme did: with Argon2id.
func legacyFingerprintHash(t *testing.T, fingerprint string) crypt.FingerprintHash {
	t.Helper()
	hash, err := crypt.GenerateHash(fingerprint)
	if err != nil {
		t.Fatalf("making legacy fingerprint hash: %v", err)
	}
	return crypt.FingerprintHash(hash)
}
