package state

import (
	"errors"
	"sync"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

// failSessionKeys replaces the session-key generator for one test. The
// generator is only called while state locks are held by a state operation.
func failSessionKeys(t *testing.T) func() {
	t.Helper()
	original := createSessionKey
	createSessionKey = func() (crypt.Key, error) {
		return "", errors.New("injected session key failure")
	}
	restore := func() { createSessionKey = original }
	t.Cleanup(restore)
	return restore
}

// pauseAfterPasswordCompare pauses every off-lock password comparison until
// release is called. count is the number of comparisons the test expects to
// coordinate; the caller passes channels closed by each spawned goroutine so
// cleanup unblocks them and waits before restoring the seam.
func pauseAfterPasswordCompare(t *testing.T, count int, finished ...<-chan struct{}) (<-chan struct{}, func()) {
	t.Helper()
	compared := make(chan struct{}, count)
	resume := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(resume) }) }
	original := passwordCompared
	passwordCompared = func() {
		select {
		case compared <- struct{}{}:
		default:
		}
		<-resume
	}
	t.Cleanup(func() {
		release()
		for _, done := range finished {
			<-done
		}
		passwordCompared = original
	})
	return compared, release
}

func TestNewClientWithSessionFailureLeavesNoClient(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	email := "atomic-register@example.com"
	fingerprint := crypt.HashFingerprint("0.0.0.0")
	restore := failSessionKeys(t)

	id, key, err := NewClientWithSession("guest", email, crypt.Key("password"), fingerprint)
	if err == nil {
		t.Fatal("expected session creation to fail")
	}
	if id != "" || key != "" {
		t.Fatalf("failed registration returned an ID or session: %q, %q", id, key)
	}
	if _, found := GetClientByEmail(email); found {
		t.Fatal("client was registered despite the session failure")
	}
	if len(clients.ByID) != 0 || len(clients.BySession) != 0 {
		t.Fatalf("partial client state after failed registration: %d clients, %d sessions", len(clients.ByID), len(clients.BySession))
	}

	restore()
	if _, _, err := NewClientWithSession("guest", email, crypt.Key("password"), fingerprint); err != nil {
		t.Fatalf("retry after failure: %v", err)
	}
	if _, found := GetClientByEmail(email); !found {
		t.Fatal("registration did not recover after the injected failure")
	}
}

func TestChangePasswordAndRotateFailureKeepsPasswordAndSessions(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	email := "atomic-password@example.com"
	id, key, err := NewClientWithSession("guest", email, crypt.Key("old-password"), crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	otherKey, err := AddSession(id, "guest", email, false, crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	restore := failSessionKeys(t)
	_, err = ChangePasswordAndRotate(email, key, "0.0.0.0", crypt.HashFingerprint("new-fingerprint"),
		crypt.Key("old-password"), crypt.Key("new-password"))
	if err == nil {
		t.Fatal("expected session rotation to fail")
	}

	client, found := GetClientByID(id)
	if !found {
		t.Fatal("client disappeared after failed rotation")
	}
	if !passwordMatches(t, "old-password", client.Password) {
		t.Fatal("password changed despite the session failure")
	}
	if passwordMatches(t, "new-password", client.Password) {
		t.Fatal("new password was applied despite the session failure")
	}
	if len(client.Sessions) != 2 {
		t.Fatalf("sessions were cleared despite the failure: %+v", client.Sessions)
	}
	if _, err := ResumeSession(key, "0.0.0.0"); err != nil {
		t.Fatalf("old session was lost after failed rotation: %v", err)
	}
	if _, err := ResumeSession(otherKey, "0.0.0.0"); err != nil {
		t.Fatalf("second session was lost after failed rotation: %v", err)
	}

	restore()
	newKey, err := ChangePasswordAndRotate(email, key, "0.0.0.0", crypt.HashFingerprint("new-fingerprint"),
		crypt.Key("old-password"), crypt.Key("new-password"))
	if err != nil {
		t.Fatalf("retry after failure: %v", err)
	}
	if _, err := ResumeSession(key, "0.0.0.0"); err == nil {
		t.Fatal("old session still valid after successful rotation")
	}
	if _, err := ResumeSession(newKey, "0.0.0.0"); err != nil {
		t.Fatalf("new session not valid after rotation: %v", err)
	}
}

func TestPasswordLoginCannotCreateSessionAfterRotation(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	email := "login-rotation@example.com"
	fingerprint := "0.0.0.0"
	id, initialKey, err := NewClientWithSession("guest", email, crypt.Key("old-password"), crypt.HashFingerprint(fingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	type loginResult struct {
		client *model.Client
		key    crypt.Key
		err    error
	}
	type rotateResult struct {
		key crypt.Key
		err error
	}
	loginDone := make(chan loginResult, 1)
	rotateDone := make(chan rotateResult, 1)
	loginFinished := make(chan struct{})
	rotateFinished := make(chan struct{})
	compared, release := pauseAfterPasswordCompare(t, 1, loginFinished, rotateFinished)

	go func() {
		defer close(loginFinished)
		client, key, err := VerifyPasswordAndAddSession(id, crypt.Key("old-password"), crypt.HashFingerprint(fingerprint))
		loginDone <- loginResult{client: client, key: key, err: err}
	}()

	<-compared

	go func() {
		defer close(rotateFinished)
		key, err := ChangePasswordAndRotate(email, initialKey, fingerprint,
			crypt.HashFingerprint("new-fingerprint"), crypt.Key("old-password"), crypt.Key("new-password"))
		rotateDone <- rotateResult{key: key, err: err}
	}()

	rotated := <-rotateDone
	if rotated.err != nil {
		t.Fatalf("rotation while login was checking the old password: %v", rotated.err)
	}

	release()
	login := <-loginDone
	if !errors.Is(login.err, ErrAuthentication) {
		t.Fatalf("login that finished after rotation: got %v, want %v", login.err, ErrAuthentication)
	}
	if login.client != nil || login.key != "" {
		t.Fatalf("login returned a client or session after rotation: %+v, %q", login.client, login.key)
	}

	if _, err := ResumeSession(rotated.key, "new-fingerprint"); err != nil {
		t.Fatalf("rotated session is not valid: %v", err)
	}
	client, found := GetClientByID(id)
	if !found {
		t.Fatal("client disappeared after rotation")
	}
	if len(client.Sessions) != 1 {
		t.Fatalf("expected only the rotated session, got %d", len(client.Sessions))
	}
	if passwordMatches(t, "old-password", client.Password) {
		t.Fatal("old password still valid after rotation")
	}
}

func TestVerifyPasswordDoesNotBlockClientWrites(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	id, _, err := NewClientWithSession("guest", "verify-off-lock@example.com", crypt.Key("password"), crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	type verifyResult struct {
		client *model.Client
		err    error
	}
	verifyDone := make(chan verifyResult, 1)
	verifyFinished := make(chan struct{})
	compared, release := pauseAfterPasswordCompare(t, 1, verifyFinished)

	go func() {
		defer close(verifyFinished)
		client, err := VerifyPassword(id, crypt.Key("password"))
		verifyDone <- verifyResult{client: client, err: err}
	}()

	<-compared

	roleDone := make(chan error, 1)
	go func() { roleDone <- ChangeClientRole(id, "admin") }()
	if err := <-roleDone; err != nil {
		t.Fatalf("client write blocked while password was being checked: %v", err)
	}

	release()
	verified := <-verifyDone
	if verified.err != nil {
		t.Fatalf("VerifyPassword: %v", verified.err)
	}
	if verified.client == nil || verified.client.Id != id {
		t.Fatalf("VerifyPassword returned the wrong client: %+v", verified.client)
	}
	client, found := GetClientByID(id)
	if !found || client.Role != "admin" {
		t.Fatalf("role change made during verification was lost: %+v", client)
	}
}

func TestVerifyPasswordCreatesNoSession(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	id, _, err := NewClientWithSession("guest", "verify@example.com", crypt.Key("password"), crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	before := len(clients.BySession)

	verified, err := VerifyPassword(id, crypt.Key("password"))
	if err != nil {
		t.Fatalf("VerifyPassword: %v", err)
	}
	if verified == nil || verified.Id != id {
		t.Fatalf("VerifyPassword returned the wrong client: %+v", verified)
	}
	if len(clients.BySession) != before {
		t.Fatalf("VerifyPassword created a session: %d -> %d", before, len(clients.BySession))
	}

	if _, err := VerifyPassword(id, crypt.Key("wrong")); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("wrong password: got %v, want %v", err, ErrAuthentication)
	}
	if len(clients.BySession) != before {
		t.Fatalf("failed VerifyPassword created a session: %d -> %d", before, len(clients.BySession))
	}
}

func TestReservationTemporaryClientFailureLeavesNoClient(t *testing.T) {
	resetReservationState(t)
	const slot utils.Epoch = 1100
	eventID := setupReservationEvent(t, 2, slot)
	email := "atomic-guest@example.com"

	restore := failSessionKeys(t)
	res := MakeReservation("0", email, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 1, eventID, slot, "")
	if res.Error == "" {
		t.Fatal("expected temporary client creation to fail")
	}
	if _, found := GetClientByEmail(email); found {
		t.Fatal("temporary client was registered despite the session failure")
	}
	if len(clients.ByID) != 0 || len(clients.BySession) != 0 {
		t.Fatalf("partial temporary client state: %d clients, %d sessions", len(clients.ByID), len(clients.BySession))
	}
	if len(reservations.ByID) != 0 {
		t.Fatalf("reservation was stored despite the failed temporary client: %+v", reservations.ByID)
	}

	restore()
	res = MakeReservation("0", email, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 1, eventID, slot, "")
	if res.Error != "" {
		t.Fatalf("retry after failure: %s", res.Error)
	}
	if _, found := GetClientByEmail(email); !found {
		t.Fatal("temporary client was not created after the injected failure cleared")
	}
}
