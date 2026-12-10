package crypt

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"
)

// useFingerprintSecret installs a known secret for one test.
func useFingerprintSecret(t *testing.T, secret []byte) {
	t.Helper()
	previous := FingerprintSecret()
	SetFingerprintSecret(secret)
	t.Cleanup(func() { SetFingerprintSecret(previous) })
}

func TestHashFingerprintIsHMACSHA256WithServerSecret(t *testing.T) {
	secret := bytes.Repeat([]byte{7}, 32)
	useFingerprintSecret(t, secret)

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("Mozilla 1.2.3.4"))
	want := FingerprintHash("hmac-sha256$" + base64.RawStdEncoding.EncodeToString(mac.Sum(nil)))

	if got := HashFingerprint("Mozilla 1.2.3.4"); got != want {
		t.Errorf("HashFingerprint = %q, want %q", got, want)
	}
}

func TestHashFingerprintDependsOnSecret(t *testing.T) {
	useFingerprintSecret(t, bytes.Repeat([]byte{1}, 32))
	first := HashFingerprint("same")
	SetFingerprintSecret(bytes.Repeat([]byte{2}, 32))
	if second := HashFingerprint("same"); second == first {
		t.Errorf("hash did not change with the secret: %q", second)
	}
}

func TestHashFingerprintDoesNoArgon2Work(t *testing.T) {
	var ops int
	t.Cleanup(ObserveHashOperationsForTest(func() { ops++ }))
	HashFingerprint("anything")
	if ops != 0 {
		t.Errorf("HashFingerprint ran %d Argon2id operations, want 0", ops)
	}
}

func TestFingerprintSecretIsGeneratedWhenUnset(t *testing.T) {
	useFingerprintSecret(t, nil)
	secret := FingerprintSecret()
	if len(secret) < 32 {
		t.Fatalf("generated secret has %d bytes, want at least 32", len(secret))
	}
	if !bytes.Equal(FingerprintSecret(), secret) {
		t.Error("secret changed between calls")
	}
}

func TestCompareFingerprint(t *testing.T) {
	useFingerprintSecret(t, bytes.Repeat([]byte{3}, 32))
	stored := HashFingerprint("browser-a")

	cases := []struct {
		name        string
		fingerprint string
		stored      FingerprintHash
		match       bool
		legacy      bool
	}{
		{"current format, same fingerprint", "browser-a", stored, true, false},
		{"current format, other fingerprint", "browser-b", stored, false, false},
		{"unknown format", "browser-a", FingerprintHash("browser-a"), false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			match, legacy, err := CompareFingerprint(tc.fingerprint, tc.stored)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if match != tc.match || legacy != tc.legacy {
				t.Errorf("CompareFingerprint = (%v, %v), want (%v, %v)", match, legacy, tc.match, tc.legacy)
			}
		})
	}
}

func TestCompareFingerprintAcceptsLegacyArgon2Hash(t *testing.T) {
	hash, err := GenerateHash("browser-a")
	if err != nil {
		t.Fatal(err)
	}
	legacy := FingerprintHash(hash)
	if !strings.HasPrefix(string(legacy), "$argon2id$") {
		t.Fatalf("expected an Argon2id hash, got %q", legacy)
	}
	match, isLegacy, err := CompareFingerprint("browser-a", legacy)
	if err != nil || !match || !isLegacy {
		t.Errorf("same fingerprint: got (%v, %v, %v), want (true, true, nil)", match, isLegacy, err)
	}
	match, isLegacy, err = CompareFingerprint("browser-b", legacy)
	if err != nil || match || !isLegacy {
		t.Errorf("other fingerprint: got (%v, %v, %v), want (false, true, nil)", match, isLegacy, err)
	}
}

func TestIsCurrentFingerprintHash(t *testing.T) {
	if !IsCurrentFingerprintHash(HashFingerprint("x")) {
		t.Error("HMAC hash not recognised as current")
	}
	legacy, _ := GenerateHash("x")
	if IsCurrentFingerprintHash(FingerprintHash(legacy)) {
		t.Error("Argon2id hash recognised as current")
	}
}
