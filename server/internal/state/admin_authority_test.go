package state

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

type enhancedAdminResult struct {
	username string
	err      error
}

func TestEnhancedAdminAuthorityRejectsRevokedSession(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	const email = "enhanced-admin@example.com"
	const fingerprint = "0.0.0.0"
	password := crypt.Key("admin-password")
	_, sessionKey, err := NewClientWithSession("admin", email, password, crypt.GenerateHash(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	done := make(chan enhancedAdminResult, 1)
	finished := make(chan struct{})
	compared, release := pauseAfterPasswordCompare(t, finished)
	go func() {
		defer close(finished)
		username, err := VerifyEnhancedAdminAuthority(password, sessionKey, fingerprint)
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
	id, sessionKey, err := NewClientWithSession("admin", email, oldPassword, crypt.GenerateHash(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	done := make(chan enhancedAdminResult, 1)
	finished := make(chan struct{})
	compared, release := pauseAfterPasswordCompare(t, finished)
	go func() {
		defer close(finished)
		username, err := VerifyEnhancedAdminAuthority(oldPassword, sessionKey, fingerprint)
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
	if username, err := VerifyEnhancedAdminAuthority(crypt.Key("new-password"), sessionKey, fingerprint); err != nil || username != email {
		t.Fatalf("new password did not authorize: username %q, err %v", username, err)
	}
}

func TestEnhancedAdminAuthorityRejectsRoleChangeAfterStart(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	const email = "enhanced-role@example.com"
	const fingerprint = "0.0.0.0"
	password := crypt.Key("admin-password")
	id, sessionKey, err := NewClientWithSession("admin", email, password, crypt.GenerateHash(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	done := make(chan enhancedAdminResult, 1)
	finished := make(chan struct{})
	compared, release := pauseAfterPasswordCompare(t, finished)
	go func() {
		defer close(finished)
		username, err := VerifyEnhancedAdminAuthority(password, sessionKey, fingerprint)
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
	if username, err := VerifyEnhancedAdminAuthority(password, sessionKey, fingerprint); err != nil || username != email {
		t.Fatalf("restored admin role did not authorize: username %q, err %v", username, err)
	}
}

func TestEnhancedAdminAuthorityRejectsExpiredSession(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	const email = "enhanced-expiry@example.com"
	const fingerprint = "0.0.0.0"
	password := crypt.Key("admin-password")
	id, sessionKey, err := NewClientWithSession("admin", email, password, crypt.GenerateHash(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	done := make(chan enhancedAdminResult, 1)
	finished := make(chan struct{})
	compared, release := pauseAfterPasswordCompare(t, finished)
	go func() {
		defer close(finished)
		username, err := VerifyEnhancedAdminAuthority(password, sessionKey, fingerprint)
		done <- enhancedAdminResult{username: username, err: err}
	}()

	<-compared
	unlock := lockClientsWrite()
	client, found := getClientByIDLocked(id)
	if !found {
		unlock()
		t.Fatal("admin client disappeared before expiry")
	}
	session := client.Sessions[sessionKey]
	session.ExpiresDt = utils.EpochNow() - 1
	client.Sessions[sessionKey] = session
	unlock()
	release()

	result := <-done
	if !errors.Is(result.err, ErrAuthentication) {
		t.Fatalf("authorization with expired session: got %v, want %v", result.err, ErrAuthentication)
	}
	if result.username != email {
		t.Fatalf("GDPR identity: got %q, want %q", result.username, email)
	}
}

// setExtraStrictSessions changes the startup config before any goroutine is
// started and restores it afterwards; config is a process-wide value.
func setExtraStrictSessions(t *testing.T, enabled bool) {
	t.Helper()
	original := c.GetConfig().EXTRA_STRICT_SESSIONS
	configFile := filepath.Join(t.TempDir(), "config.json")
	write := func(value bool) {
		t.Helper()
		contents := fmt.Sprintf(`{"EXTRA_STRICT_SESSIONS": %t}`, value)
		if err := os.WriteFile(configFile, []byte(contents), 0o600); err != nil {
			t.Fatalf("write config: %v", err)
		}
		c.LoadConfig(configFile)
	}
	write(enabled)
	t.Cleanup(func() { write(original) })
}

func TestEnhancedAdminAuthorityRejectsWrongFingerprint(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)
	setExtraStrictSessions(t, true)

	const email = "enhanced-fingerprint@example.com"
	const fingerprint = "correct-print"
	const wrongFingerprint = "wrong-print"
	password := crypt.Key("admin-password")
	id, sessionKey, err := NewClientWithSession("admin", email, password, crypt.GenerateHash(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	wrongKey, err := AddSession(id, "admin", email, false, crypt.GenerateHash(wrongFingerprint))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	if username, err := VerifyEnhancedAdminAuthority(password, wrongKey, fingerprint); err == nil {
		t.Fatalf("authorization succeeded with a mismatched fingerprint for %q", username)
	} else if username != email {
		t.Fatalf("GDPR identity: got %q, want %q", username, email)
	}
	if username, err := VerifyEnhancedAdminAuthority(password, sessionKey, fingerprint); err != nil || username != email {
		t.Fatalf("matching fingerprint did not authorize: username %q, err %v", username, err)
	}
}

func TestEnhancedAdminAuthorityCreatesNoSession(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	const email = "enhanced-no-session@example.com"
	const fingerprint = "0.0.0.0"
	password := crypt.Key("admin-password")
	_, sessionKey, err := NewClientWithSession("admin", email, password, crypt.GenerateHash(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	before := len(clients.BySession)

	if username, err := VerifyEnhancedAdminAuthority(password, sessionKey, fingerprint); err != nil || username != email {
		t.Fatalf("authorization failed: username %q, err %v", username, err)
	}
	if len(clients.BySession) != before {
		t.Fatalf("successful check created a session: %d -> %d", before, len(clients.BySession))
	}
	if _, err := VerifyEnhancedAdminAuthority(crypt.Key("wrong-password"), sessionKey, fingerprint); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("wrong password: got %v, want %v", err, ErrAuthentication)
	}
	if len(clients.BySession) != before {
		t.Fatalf("failed check created a session: %d -> %d", before, len(clients.BySession))
	}
}
