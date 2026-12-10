package trusteddevice

import (
	"strings"
	"testing"
	"time"

	"github.com/JValtteri/qure/server/internal/crypt"
)

const (
	testClient  crypt.ID = "client-A"
	testBinding          = "$argon2id$v=19$m=19456,t=2,p=1$salt$hash"
	testMaxAge           = 90 * 24 * time.Hour
)

var issuedAt = time.Unix(5_000_000, 0)

func issue(t *testing.T) string {
	t.Helper()
	token, err := Issue(testClient, testBinding, issuedAt)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	return token
}

func TestIssuedTokenVerifiesForItsAccount(t *testing.T) {
	token := issue(t)

	device, ok := Verify(token, testClient, testBinding, issuedAt.Add(time.Hour), testMaxAge)
	if !ok {
		t.Fatalf("a fresh token for its own account did not verify")
	}
	if device == "" {
		t.Errorf("Verify returned an empty device key")
	}
}

func TestEachTokenNamesADifferentDevice(t *testing.T) {
	first, _ := Verify(issue(t), testClient, testBinding, issuedAt, testMaxAge)
	second, _ := Verify(issue(t), testClient, testBinding, issuedAt, testMaxAge)
	if first == second {
		t.Errorf("two issued tokens share device key %q", first)
	}
}

func TestTokenDoesNotContainTheBinding(t *testing.T) {
	if token := issue(t); strings.Contains(token, "argon2id") || strings.Contains(token, "salt") {
		t.Errorf("token %q exposes the password hash it is bound to", token)
	}
}

func TestTokenIsCookieSafe(t *testing.T) {
	for _, r := range issue(t) {
		ok := r == '.' || r == '-' || r == '_' ||
			(r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !ok {
			t.Fatalf("token contains %q, not safe in a cookie value", r)
		}
	}
}

func TestTokenRejected(t *testing.T) {
	token := issue(t)
	parts := strings.Split(token, ".")
	tamperedTime := strings.Join(append(append([]string{}, parts[:2]...), append([]string{"5000001"}, parts[3:]...)...), ".")
	// Change a character in the middle of the signature: the last one may
	// hold only padding bits.
	flipped := []byte(token)
	middle := len(flipped) - 10
	if flipped[middle] == 'A' {
		flipped[middle] = 'B'
	} else {
		flipped[middle] = 'A'
	}
	unpadded := []byte(token)
	last := len(unpadded) - 1
	if unpadded[last] == 'A' {
		unpadded[last] = 'B'
	} else {
		unpadded[last] = 'A'
	}

	cases := []struct {
		name    string
		token   string
		client  crypt.ID
		binding string
		now     time.Time
	}{
		{"empty", "", testClient, testBinding, issuedAt},
		{"garbage", "not-a-token", testClient, testBinding, issuedAt},
		{"tampered signature", string(flipped), testClient, testBinding, issuedAt},
		{"tampered last character", string(unpadded), testClient, testBinding, issuedAt},
		{"tampered issue time", tamperedTime, testClient, testBinding, issuedAt},
		{"other account", token, "client-B", testBinding, issuedAt},
		{"password changed", token, testClient, testBinding + "x", issuedAt},
		{"expired", token, testClient, testBinding, issuedAt.Add(testMaxAge + time.Second)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := Verify(tc.token, tc.client, tc.binding, tc.now, testMaxAge); ok {
				t.Errorf("token accepted")
			}
		})
	}
}

func TestTokenValidUntilMaxAge(t *testing.T) {
	if _, ok := Verify(issue(t), testClient, testBinding, issuedAt.Add(testMaxAge), testMaxAge); !ok {
		t.Errorf("token rejected at exactly its max age")
	}
}

func TestTokenSignedWithServerSecret(t *testing.T) {
	t.Cleanup(func() { crypt.SetFingerprintSecret(nil) })
	crypt.SetFingerprintSecret([]byte("first-secret-first-secret-first-"))
	token := issue(t)

	crypt.SetFingerprintSecret([]byte("other-secret-other-secret-other-"))
	if _, ok := Verify(token, testClient, testBinding, issuedAt, testMaxAge); ok {
		t.Errorf("token verified under a different server secret")
	}
}
