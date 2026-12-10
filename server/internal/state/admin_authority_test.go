package state

import (
	"errors"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

type enhancedAdminResult struct {
	username string
	err      error
}

// adminCredentials bundles the state-owned credential fields for test calls.
func adminCredentials(email string, password crypt.Key, sessionKey crypt.Key, fingerprint string) Credentials {
	return Credentials{
		User:        email,
		Password:    password,
		SessionKey:  sessionKey,
		Fingerprint: fingerprint,
	}
}

// expireSessionForTest is a clearly marked setup helper: it writes the
// internal session map under the client write lock to force a session expiry
// that cannot be produced deterministically through a public operation.
func expireSessionForTest(t *testing.T, sessionKey crypt.Key) {
	t.Helper()
	unlock := lockClientsWrite()
	defer unlock()
	client, found := clients.BySession[sessionKey]
	if !found {
		t.Fatal("session not found before expiry was injected")
	}
	session := client.Sessions[sessionKey]
	session.ExpiresDt = utils.EpochNow() - 1
	client.Sessions[sessionKey] = session
}

func TestEnhancedAdminAuthorityRejectsRevokedSession(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	const email = "enhanced-admin@example.com"
	const fingerprint = "0.0.0.0"
	password := crypt.Key("admin-password")
	_, sessionKey, err := NewClientWithSession("admin", email, password, crypt.HashFingerprint(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	done := make(chan enhancedAdminResult, 1)
	finished := make(chan struct{})
	compared, release := pauseAfterPasswordCompare(t, 1, finished)
	go func() {
		defer close(finished)
		username, err := VerifyEnhancedAdminAuthority(adminCredentials(email, password, sessionKey, fingerprint))
		done <- enhancedAdminResult{username: username, err: err}
	}()

	<-compared
	if err := RemoveSession(sessionKey); err != nil {
		t.Fatalf("RemoveSession: %v", err)
	}
	release()

	result := <-done
	if result.err == nil {
		t.Fatal("authorization succeeded with a session revoked after the password check started")
	}
	if !errors.Is(result.err, ErrAuthentication) {
		t.Fatalf("got %v, want %v", result.err, ErrAuthentication)
	}
	if result.username != email {
		t.Fatalf("GDPR identity: got %q, want %q", result.username, email)
	}
}

func TestEnhancedAdminAuthorityRejectsPasswordChangeAfterStart(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	const email = "enhanced-password@example.com"
	const fingerprint = "0.0.0.0"
	oldPassword := crypt.Key("old-password")
	id, sessionKey, err := NewClientWithSession("admin", email, oldPassword, crypt.HashFingerprint(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	done := make(chan enhancedAdminResult, 1)
	finished := make(chan struct{})
	compared, release := pauseAfterPasswordCompare(t, 1, finished)
	go func() {
		defer close(finished)
		username, err := VerifyEnhancedAdminAuthority(adminCredentials(email, oldPassword, sessionKey, fingerprint))
		done <- enhancedAdminResult{username: username, err: err}
	}()

	<-compared
	if err := ChangeClientPassword(id, crypt.Key("new-password")); err != nil {
		t.Fatalf("ChangeClientPassword: %v", err)
	}
	release()

	result := <-done
	if !errors.Is(result.err, ErrAuthentication) {
		t.Fatalf("authorization with rotated password: got %v, want %v", result.err, ErrAuthentication)
	}
	if result.username != email {
		t.Fatalf("GDPR identity: got %q, want %q", result.username, email)
	}
	if username, err := VerifyEnhancedAdminAuthority(adminCredentials(email, crypt.Key("new-password"), sessionKey, fingerprint)); err != nil || username != email {
		t.Fatalf("new password did not authorize: username %q, err %v", username, err)
	}
}

func TestEnhancedAdminAuthorityRejectsRoleChangeAfterStart(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	const email = "enhanced-role@example.com"
	const fingerprint = "0.0.0.0"
	password := crypt.Key("admin-password")
	id, sessionKey, err := NewClientWithSession("admin", email, password, crypt.HashFingerprint(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	done := make(chan enhancedAdminResult, 1)
	finished := make(chan struct{})
	compared, release := pauseAfterPasswordCompare(t, 1, finished)
	go func() {
		defer close(finished)
		username, err := VerifyEnhancedAdminAuthority(adminCredentials(email, password, sessionKey, fingerprint))
		done <- enhancedAdminResult{username: username, err: err}
	}()

	<-compared
	if err := ChangeClientRole(id, "guest"); err != nil {
		t.Fatalf("ChangeClientRole: %v", err)
	}
	release()

	result := <-done
	if !errors.Is(result.err, ErrAuthentication) {
		t.Fatalf("authorization after role change: got %v, want %v", result.err, ErrAuthentication)
	}
	if result.username != email {
		t.Fatalf("GDPR identity: got %q, want %q", result.username, email)
	}
	if err := ChangeClientRole(id, "admin"); err != nil {
		t.Fatalf("restore role: %v", err)
	}
	if username, err := VerifyEnhancedAdminAuthority(adminCredentials(email, password, sessionKey, fingerprint)); err != nil || username != email {
		t.Fatalf("restored admin role did not authorize: username %q, err %v", username, err)
	}
}

func TestEnhancedAdminAuthorityRejectsExpiredSession(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	const email = "enhanced-expiry@example.com"
	const fingerprint = "0.0.0.0"
	password := crypt.Key("admin-password")
	_, sessionKey, err := NewClientWithSession("admin", email, password, crypt.HashFingerprint(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	done := make(chan enhancedAdminResult, 1)
	finished := make(chan struct{})
	compared, release := pauseAfterPasswordCompare(t, 1, finished)
	go func() {
		defer close(finished)
		username, err := VerifyEnhancedAdminAuthority(adminCredentials(email, password, sessionKey, fingerprint))
		done <- enhancedAdminResult{username: username, err: err}
	}()

	<-compared
	expireSessionForTest(t, sessionKey)
	release()

	result := <-done
	if !errors.Is(result.err, ErrAuthentication) {
		t.Fatalf("authorization with expired session: got %v, want %v", result.err, ErrAuthentication)
	}
	if result.username != email {
		t.Fatalf("GDPR identity: got %q, want %q", result.username, email)
	}
}

func TestEnhancedAdminAuthorityRejectsWrongFingerprint(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)
	// Test setup only: set the startup config directly before any goroutine
	// starts, then restore it. There is no runtime config reload.
	restoreStrict := c.SetExtraStrictSessionsForTest(true)
	t.Cleanup(restoreStrict)

	const email = "enhanced-fingerprint@example.com"
	const fingerprint = "correct-print"
	const wrongFingerprint = "wrong-print"
	password := crypt.Key("admin-password")
	id, sessionKey, err := NewClientWithSession("admin", email, password, crypt.HashFingerprint(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	wrongKey, err := AddSession(id, "admin", email, false, crypt.HashFingerprint(wrongFingerprint))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	if username, err := VerifyEnhancedAdminAuthority(adminCredentials(email, password, wrongKey, fingerprint)); err == nil {
		t.Fatalf("authorization succeeded with a mismatched fingerprint for %q", username)
	} else if username != email {
		t.Fatalf("GDPR identity: got %q, want %q", username, email)
	}
	if username, err := VerifyEnhancedAdminAuthority(adminCredentials(email, password, sessionKey, fingerprint)); err != nil || username != email {
		t.Fatalf("matching fingerprint did not authorize: username %q, err %v", username, err)
	}
}

// The enhanced admin transaction checks the supplied fingerprint on its own,
// so a counterfeit session key cannot authorize an admin action when the
// optional EXTRA_STRICT_SESSIONS mode is left at its default (off).
func TestEnhancedAdminAuthorityRejectsWrongFingerprintByDefault(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	const email = "enhanced-default-fingerprint@example.com"
	const fingerprint = "correct-print"
	password := crypt.Key("admin-password")
	_, sessionKey, err := NewClientWithSession("admin", email, password, crypt.HashFingerprint(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	if username, err := VerifyEnhancedAdminAuthority(adminCredentials(email, password, sessionKey, "wrong-print")); err == nil {
		t.Fatalf("authorization succeeded with a mismatched fingerprint for %q", username)
	} else if username != email {
		t.Fatalf("GDPR identity: got %q, want %q", username, email)
	}

	if username, err := VerifyEnhancedAdminAuthority(adminCredentials(email, password, sessionKey, fingerprint)); err != nil || username != email {
		t.Fatalf("matching fingerprint did not authorize: username %q, err %v", username, err)
	}
}

func TestEnhancedAdminAuthorityCreatesNoSession(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	const email = "enhanced-no-session@example.com"
	const fingerprint = "0.0.0.0"
	password := crypt.Key("admin-password")
	id, sessionKey, err := NewClientWithSession("admin", email, password, crypt.HashFingerprint(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	client, found := GetClientByID(id)
	if !found {
		t.Fatal("admin client not found")
	}
	before := len(client.Sessions)

	if username, err := VerifyEnhancedAdminAuthority(adminCredentials(email, password, sessionKey, fingerprint)); err != nil || username != email {
		t.Fatalf("authorization failed: username %q, err %v", username, err)
	}
	client, found = GetClientByID(id)
	if !found || len(client.Sessions) != before {
		t.Fatalf("successful check created a session: %d -> %d", before, len(client.Sessions))
	}
	if _, err := VerifyEnhancedAdminAuthority(adminCredentials(email, crypt.Key("wrong-password"), sessionKey, fingerprint)); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("wrong password: got %v, want %v", err, ErrAuthentication)
	}
	client, found = GetClientByID(id)
	if !found || len(client.Sessions) != before {
		t.Fatalf("failed check created a session: %d -> %d", before, len(client.Sessions))
	}
}
