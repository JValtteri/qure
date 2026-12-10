package crypt

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"log"
	"strings"
	"sync"
)

// fingerprintHashPrefix marks a fingerprint hash made with HashFingerprint.
// A stored fingerprint hash without it was made by an older version.
const fingerprintHashPrefix = "hmac-sha256$"

// legacyFingerprintHashPrefix marks fingerprint hashes stored before the
// HMAC scheme, when fingerprints were hashed with Argon2id.
const legacyFingerprintHashPrefix = "$argon2id$"

const fingerprintSecretLength = 32

// FingerprintHash is a stored hash of a client fingerprint: an HMAC made by
// HashFingerprint, or a legacy Argon2id hash. It is a separate type from the
// password Hash so the two cannot be mixed up. Gob stores both as plain
// strings, so state files written when sessions held a Hash still load.
type FingerprintHash string

// fingerprintSecret keys the fingerprint HMAC. It is persisted with the server
// state, so hashes stay valid across restarts. It must never be logged.
var fingerprintSecret struct {
	mu     sync.Mutex
	secret []byte
}

// FingerprintSecret returns the secret that keys fingerprint hashes,
// generating one on first use if none has been loaded. The caller must not
// log or expose it; it is returned only so it can be persisted.
func FingerprintSecret() []byte {
	fingerprintSecret.mu.Lock()
	defer fingerprintSecret.mu.Unlock()
	if len(fingerprintSecret.secret) == 0 {
		secret := make([]byte, fingerprintSecretLength)
		if _, err := rand.Read(secret); err != nil {
			// crypto/rand does not fail on supported platforms.
			log.Fatalf("Error generating the fingerprint secret: %v\n", err)
		}
		fingerprintSecret.secret = secret
	}
	return append([]byte(nil), fingerprintSecret.secret...)
}

// SetFingerprintSecret installs a persisted secret. An empty secret clears it,
// so the next use generates a new one.
func SetFingerprintSecret(secret []byte) {
	fingerprintSecret.mu.Lock()
	defer fingerprintSecret.mu.Unlock()
	fingerprintSecret.secret = append([]byte(nil), secret...)
}

// HashFingerprint hashes a client fingerprint with HMAC-SHA-256 keyed by the
// server secret. A fingerprint is a low-entropy, non-secret value, not a
// password, so a slow KDF would add cost but no protection.
func HashFingerprint(fingerprint string) FingerprintHash {
	mac := hmac.New(sha256.New, FingerprintSecret())
	mac.Write([]byte(fingerprint))
	return FingerprintHash(fingerprintHashPrefix + base64.RawStdEncoding.EncodeToString(mac.Sum(nil)))
}

// IsCurrentFingerprintHash reports whether a stored fingerprint hash uses the
// current HMAC scheme.
func IsCurrentFingerprintHash(stored FingerprintHash) bool {
	return strings.HasPrefix(string(stored), fingerprintHashPrefix)
}

// CompareFingerprint reports whether a fingerprint matches a stored hash.
// legacy is true when the stored hash is an Argon2id hash from before the HMAC
// scheme; only that case does Argon2id work, so it can return ErrBusy. A
// stored value in any other format never matches.
func CompareFingerprint(fingerprint string, stored FingerprintHash) (match bool, legacy bool, err error) {
	if IsCurrentFingerprintHash(stored) {
		return hmac.Equal([]byte(HashFingerprint(fingerprint)), []byte(stored)), false, nil
	}
	if strings.HasPrefix(string(stored), legacyFingerprintHashPrefix) {
		match, err := CompareToHash(fingerprint, Hash(stored))
		return match, true, err
	}
	return false, false, nil
}
