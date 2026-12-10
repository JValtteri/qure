// Package trusteddevice issues and checks trusted-device tokens: signed
// values a browser keeps after a successful login, so a later login from the
// same browser can be told apart from a password-guessing attacker (the OWASP
// "device cookie" defence).
//
// A token names the account by client ID, carries a random nonce and its
// issue time, and is signed with an HMAC keyed by a key derived from the
// persisted server secret (crypt.FingerprintSecret). The signature also
// covers a binding value that the token does not contain: the account's
// stored password hash. Any password change or reset gives the account a new
// hash, so every token issued before it stops verifying; deleting the account
// removes its client ID, which has the same effect.
package trusteddevice

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"github.com/JValtteri/qure/server/internal/crypt"
)

const (
	version     = "v1"
	nonceLength = 16
	// keyLabel derives the token key from the server secret, so a token MAC
	// can never be confused with a fingerprint HMAC made with the same secret.
	keyLabel = "qure trusted-device token key v1"
)

var encoding = base64.RawURLEncoding.Strict()

// Issue returns a new token for clientID, bound to binding (the account's
// stored password hash) and stamped with now.
func Issue(clientID crypt.ID, binding string, now time.Time) (string, error) {
	nonce := make([]byte, nonceLength)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	unsigned := strings.Join([]string{
		version,
		encoding.EncodeToString([]byte(clientID)),
		strconv.FormatInt(now.Unix(), 10),
		encoding.EncodeToString(nonce),
	}, ".")
	return unsigned + "." + encoding.EncodeToString(sign(unsigned, binding)), nil
}

// Verify reports whether token is a genuine, unexpired token for clientID
// issued while the account's password hash was binding. When it is, device
// is a key unique to the token, for counting its failed logins.
func Verify(token string, clientID crypt.ID, binding string, now time.Time, maxAge time.Duration) (device string, ok bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 5 || parts[0] != version {
		return "", false
	}
	unsigned := strings.Join(parts[:4], ".")
	mac, err := encoding.DecodeString(parts[4])
	if err != nil || !hmac.Equal(mac, sign(unsigned, binding)) {
		return "", false
	}
	id, err := encoding.DecodeString(parts[1])
	if err != nil || crypt.ID(id) != clientID {
		return "", false
	}
	issued, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || now.Sub(time.Unix(issued, 0)) > maxAge {
		return "", false
	}
	return parts[3], true
}

func sign(unsigned string, binding string) []byte {
	mac := hmac.New(sha256.New, tokenKey())
	mac.Write([]byte(unsigned))
	mac.Write([]byte{0})
	mac.Write([]byte(binding))
	return mac.Sum(nil)
}

func tokenKey() []byte {
	derive := hmac.New(sha256.New, crypt.FingerprintSecret())
	derive.Write([]byte(keyLabel))
	return derive.Sum(nil)
}
