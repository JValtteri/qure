package state

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
)

func countArgon2Operations(t *testing.T) *atomic.Int64 {
	t.Helper()
	var count atomic.Int64
	t.Cleanup(crypt.ObserveHashOperationsForTest(func() { count.Add(1) }))
	return &count
}

func newSessionTestClient(t *testing.T, email string) crypt.ID {
	t.Helper()
	ResetClients()
	client, err := NewClient("guest", email, crypt.Key("password"), false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client.Id
}

func TestStrictSessionChecksFingerprintWithHMAC(t *testing.T) {
	t.Cleanup(c.SetExtraStrictSessionsForTest(true))
	id := newSessionTestClient(t, "strict-hmac@example.com")
	key, err := AddSession(id, "guest", "strict-hmac@example.com", false, crypt.HashFingerprint("browser-a"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	ops := countArgon2Operations(t)

	if _, err := ResumeSession(key, "browser-a"); err != nil {
		t.Errorf("matching fingerprint rejected: %v", err)
	}
	if _, err := ResumeSession(key, "browser-b"); err == nil {
		t.Error("different fingerprint accepted")
	}
	if got := ops.Load(); got != 0 {
		t.Errorf("session checks ran %d Argon2id operations, want 0", got)
	}
}

func TestSessionsPerClientAreCappedDroppingTheOldest(t *testing.T) {
	t.Cleanup(c.SetMaxSessionsPerClientForTest(3))
	email := "capped@example.com"
	id := newSessionTestClient(t, email)

	var keys []crypt.Key
	for range 5 {
		key, err := AddSession(id, "guest", email, false, crypt.HashFingerprint("fp"))
		if err != nil {
			t.Fatalf("AddSession: %v", err)
		}
		keys = append(keys, key)
	}

	client, _ := GetClientByID(id)
	if got := len(client.Sessions); got != 3 {
		t.Errorf("client has %d sessions, want 3", got)
	}
	for i, key := range keys {
		_, found := GetClientBySession(key)
		if want := i >= 2; found != want {
			t.Errorf("session %d found=%v, want %v", i, found, want)
		}
	}
}

func TestSessionCapAppliesToLogin(t *testing.T) {
	t.Cleanup(c.SetMaxSessionsPerClientForTest(2))
	email := "capped-login@example.com"
	id := newSessionTestClient(t, email)

	var keys []crypt.Key
	for range 3 {
		_, key, err := VerifyPasswordAndAddSession(id, crypt.Key("password"), crypt.HashFingerprint("fp"))
		if err != nil {
			t.Fatalf("VerifyPasswordAndAddSession: %v", err)
		}
		keys = append(keys, key)
	}
	if _, found := GetClientBySession(keys[0]); found {
		t.Error("oldest login session survived the cap")
	}
	for _, key := range keys[1:] {
		if _, found := GetClientBySession(key); !found {
			t.Error("a newer login session was dropped")
		}
	}
}

func TestSessionCapKeepsSessionsSavedBeforeIssueTimesExisted(t *testing.T) {
	t.Cleanup(c.SetMaxSessionsPerClientForTest(2))
	email := "capped-legacy@example.com"
	id := newSessionTestClient(t, email)
	old, err := AddSession(id, "guest", email, false, crypt.HashFingerprint("fp"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	// A session loaded from an older db.gob has no issue time.
	func() {
		defer lockClientsWrite()()
		client := clients.ByID[id]
		session := client.Sessions[old]
		session.IssuedNano = 0
		client.Sessions[old] = session
	}()
	newer, _ := AddSession(id, "guest", email, false, crypt.HashFingerprint("fp"))
	newest, _ := AddSession(id, "guest", email, false, crypt.HashFingerprint("fp"))

	if _, found := GetClientBySession(old); found {
		t.Error("the session without an issue time should be dropped first")
	}
	for _, key := range []crypt.Key{newer, newest} {
		if _, found := GetClientBySession(key); !found {
			t.Error("a newer session was dropped")
		}
	}
}

// Migration: sessions stored before the upgrade hold an Argon2id fingerprint hash.

func addLegacySession(t *testing.T, id crypt.ID, email string, fingerprint string) crypt.Key {
	t.Helper()
	key, err := AddSession(id, "guest", email, false, legacyFingerprintHash(t, fingerprint))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	return key
}

func TestLegacySessionKeepsWorkingWithStrictSessionsOff(t *testing.T) {
	t.Cleanup(c.SetExtraStrictSessionsForTest(false))
	email := "legacy-relaxed@example.com"
	id := newSessionTestClient(t, email)
	key := addLegacySession(t, id, email, "old-browser")
	ops := countArgon2Operations(t)

	if _, err := ResumeSession(key, "new-browser"); err != nil {
		t.Fatalf("legacy session rejected: %v", err)
	}
	if got := ops.Load(); got != 0 {
		t.Errorf("resuming ran %d Argon2id operations, want 0", got)
	}

	// The hash was re-stored in the HMAC format: turning strict sessions on
	// now checks the fingerprint seen on that use, without Argon2id.
	t.Cleanup(c.SetExtraStrictSessionsForTest(true))
	if _, err := ResumeSession(key, "new-browser"); err != nil {
		t.Errorf("re-stored fingerprint rejected: %v", err)
	}
	if got := ops.Load(); got != 0 {
		t.Errorf("strict check of a re-stored hash ran %d Argon2id operations, want 0", got)
	}
}

func TestLegacySessionWithStrictSessionsOn(t *testing.T) {
	t.Cleanup(c.SetExtraStrictSessionsForTest(true))
	email := "legacy-strict@example.com"
	id := newSessionTestClient(t, email)
	key := addLegacySession(t, id, email, "old-browser")
	ops := countArgon2Operations(t)

	if _, err := ResumeSession(key, "old-browser"); err != nil {
		t.Fatalf("legacy session with its own fingerprint rejected: %v", err)
	}
	if got := ops.Swap(0); got != 1 {
		t.Errorf("first legacy check ran %d Argon2id operations, want 1", got)
	}
	if _, err := ResumeSession(key, "old-browser"); err != nil {
		t.Fatalf("re-stored session rejected: %v", err)
	}
	if got := ops.Load(); got != 0 {
		t.Errorf("check after re-storing ran %d Argon2id operations, want 0", got)
	}
	if _, err := ResumeSession(key, "other-browser"); err == nil {
		t.Error("re-stored session accepted a different fingerprint")
	}
}

func TestLegacySessionWithStrictSessionsOnRejectsOtherFingerprint(t *testing.T) {
	t.Cleanup(c.SetExtraStrictSessionsForTest(true))
	email := "legacy-strict-other@example.com"
	id := newSessionTestClient(t, email)
	key := addLegacySession(t, id, email, "old-browser")

	if _, err := ResumeSession(key, "other-browser"); err == nil {
		t.Error("legacy session accepted a different fingerprint")
	}
	if _, found := GetClientBySession(key); found {
		t.Error("a session that failed the fingerprint check should be removed")
	}
}

func TestBusyLegacyCheckKeepsTheSession(t *testing.T) {
	t.Cleanup(c.SetExtraStrictSessionsForTest(true))
	email := "legacy-busy@example.com"
	id := newSessionTestClient(t, email)
	key := addLegacySession(t, id, email, "old-browser")
	t.Cleanup(crypt.SetHashConcurrencyForTest(1, time.Millisecond))
	release := holdArgon2Slot(t)

	_, err := ResumeSession(key, "old-browser")
	release()
	if !errors.Is(err, crypt.ErrBusy) {
		t.Fatalf("got %v, want ErrBusy", err)
	}
	if _, err := ResumeSession(key, "old-browser"); err != nil {
		t.Errorf("session lost after a busy check: %v", err)
	}
}

// holdArgon2Slot occupies one Argon2id slot until the returned function runs.
func holdArgon2Slot(t *testing.T) func() {
	t.Helper()
	held := make(chan struct{})
	release := make(chan struct{})
	var once atomic.Bool
	restore := crypt.ObserveHashOperationsForTest(func() {
		if once.CompareAndSwap(false, true) {
			close(held)
			<-release
		}
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		crypt.GenerateHash("hold")
	}()
	<-held
	return func() {
		close(release)
		<-done
		restore()
	}
}
