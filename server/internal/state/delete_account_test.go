package state

import (
	"errors"
	"sync"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

// pausePasswordCompares blocks every off-lock password comparison until
// release is called. It signals each comparison so a test can wait for all
// concurrent attempts to reach the re-check before changing live credentials.
func pausePasswordCompares(t *testing.T, count int, finished ...<-chan struct{}) (<-chan struct{}, func()) {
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

type deleteAccountFixture struct {
	email         string
	id            crypt.ID
	key           crypt.Key
	otherKey      crypt.Key
	eventID       crypt.ID
	reservationID crypt.ID
	slot          utils.Epoch
}

type deleteAttempts struct {
	results  <-chan error
	compared <-chan struct{}
	release  func()
	finished int
}

func setupDeleteAccount(t *testing.T, email string) deleteAccountFixture {
	t.Helper()
	resetReservationState(t)
	const slot utils.Epoch = 1100
	eventID := setupReservationEvent(t, 2, slot)
	key := setupReservationClient(t, email)
	client, found := GetClientByEmail(email)
	if !found {
		t.Fatal("client not found after setup")
	}
	otherKey, err := AddSession(client.Id, client.Role, email, false, crypt.GenerateHash("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	res := MakeReservation(key, email, "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 1, eventID, slot, "")
	if res.Error != "" {
		t.Fatalf("MakeReservation: %s", res.Error)
	}
	return deleteAccountFixture{
		email:         email,
		id:            client.Id,
		key:           key,
		otherKey:      otherKey,
		eventID:       eventID,
		reservationID: res.Id,
		slot:          slot,
	}
}

// startDeleteAttempts launches several deletion requests and pauses each one
// after its off-lock password comparison but before the live re-check.
func startDeleteAttempts(t *testing.T, f deleteAccountFixture, password crypt.Key, count int) deleteAttempts {
	t.Helper()
	results := make(chan error, count)
	finished := make([]<-chan struct{}, 0, count)
	dones := make([]chan struct{}, 0, count)
	for i := 0; i < count; i++ {
		done := make(chan struct{})
		dones = append(dones, done)
		finished = append(finished, done)
	}
	compared, release := pausePasswordCompares(t, count, finished...)
	for _, done := range dones {
		go func(done chan struct{}) {
			defer close(done)
			results <- RemoveClientWithCredentials(f.email, f.key, "0.0.0.0", password)
		}(done)
	}
	return deleteAttempts{results: results, compared: compared, release: release, finished: count}
}

func (a deleteAttempts) awaitComparisons(t *testing.T) {
	t.Helper()
	for i := 0; i < a.finished; i++ {
		<-a.compared
	}
}

func assertDeleteRejected(t *testing.T, a deleteAttempts) {
	t.Helper()
	for i := 0; i < a.finished; i++ {
		if err := <-a.results; !errors.Is(err, ErrAuthentication) {
			t.Fatalf("delete attempt %d: got %v, want %v", i, err, ErrAuthentication)
		}
	}
}

func assertReservationIntact(t *testing.T, f deleteAccountFixture) {
	t.Helper()
	if _, found := GetClientByEmail(f.email); !found {
		t.Fatal("client was deleted by a rejected attempt")
	}
	if _, found := GetClientByID(f.id); !found {
		t.Fatal("client ID index was cleared by a rejected attempt")
	}
	if _, found := GetReservationView(f.reservationID); !found {
		t.Fatal("reservation was deleted by a rejected attempt")
	}
	event, err := GetEvent(f.eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	if countID(event.Timeslots[f.slot].Reservations, f.reservationID) == 0 &&
		countID(event.Timeslots[f.slot].Queue, f.reservationID) == 0 {
		t.Fatal("reservation was removed from its timeslot by a rejected attempt")
	}
}

func assertSessionIndexIntact(t *testing.T, key crypt.Key) {
	t.Helper()
	if _, found := GetClientBySession(key); !found {
		t.Fatalf("session %q was removed by a rejected attempt", key)
	}
}

// A session revoked while deletion is checking the password must not authorize
// deletion of the client or any of its reservations.
func TestRemoveClientWithCredentialsRejectsRevokedSession(t *testing.T) {
	f := setupDeleteAccount(t, "delete-revoked@example.com")
	attempts := startDeleteAttempts(t, f, crypt.Key("password"), 4)
	attempts.awaitComparisons(t)

	if err := RemoveSession(f.key); err != nil {
		t.Fatalf("RemoveSession: %v", err)
	}
	attempts.release()
	assertDeleteRejected(t, attempts)

	assertReservationIntact(t, f)
	assertSessionIndexIntact(t, f.otherKey)
	if _, found := GetClientBySession(f.key); found {
		t.Fatal("revoked session is still indexed")
	}
}

// Expiring the session during the off-lock comparison has the same effect: the
// locked re-check must reject the request without deleting the account.
func TestRemoveClientWithCredentialsRejectsExpiredSession(t *testing.T) {
	f := setupDeleteAccount(t, "delete-expired@example.com")
	attempts := startDeleteAttempts(t, f, crypt.Key("password"), 4)
	attempts.awaitComparisons(t)

	unlock := lockClientsWrite()
	client, found := getClientByIDLocked(f.id)
	if !found {
		unlock()
		t.Fatal("client disappeared before expiry was injected")
	}
	session := client.Sessions[f.key]
	session.ExpiresDt = utils.EpochNow() - 1
	client.Sessions[f.key] = session
	unlock()

	attempts.release()
	assertDeleteRejected(t, attempts)

	assertReservationIntact(t, f)
	assertSessionIndexIntact(t, f.otherKey)
	if _, found := GetClientBySession(f.key); found {
		t.Fatal("expired session is still indexed")
	}
}

// Rotating the password while deletion checks the old one must leave the
// account, its reservations and both session indexes untouched.
func TestRemoveClientWithCredentialsRejectsRotatedPassword(t *testing.T) {
	f := setupDeleteAccount(t, "delete-rotated@example.com")
	attempts := startDeleteAttempts(t, f, crypt.Key("password"), 4)
	attempts.awaitComparisons(t)

	if err := ChangeClientPassword(f.id, crypt.Key("rotated-password")); err != nil {
		t.Fatalf("ChangeClientPassword: %v", err)
	}
	attempts.release()
	assertDeleteRejected(t, attempts)

	assertReservationIntact(t, f)
	assertSessionIndexIntact(t, f.key)
	assertSessionIndexIntact(t, f.otherKey)
	client, found := GetClientByEmail(f.email)
	if !found {
		t.Fatal("client disappeared after password rotation")
	}
	if !crypt.CompareToHash("rotated-password", client.Password) {
		t.Fatal("rotated password was not stored")
	}
	if crypt.CompareToHash("password", client.Password) {
		t.Fatal("old password still matches after rotation")
	}
}

// With an unchanged session and password, deletion removes the same client and
// cleans up all of its indexes and reservations.
func TestRemoveClientWithCredentialsDeletesAuthorizedClient(t *testing.T) {
	f := setupDeleteAccount(t, "delete-authorized@example.com")

	if err := RemoveClientWithCredentials(f.email, f.key, "0.0.0.0", crypt.Key("password")); err != nil {
		t.Fatalf("RemoveClientWithCredentials: %v", err)
	}
	if _, found := GetClientByEmail(f.email); found {
		t.Fatal("deleted client still found by email")
	}
	if _, found := GetClientByID(f.id); found {
		t.Fatal("deleted client still found by ID")
	}
	if _, found := GetClientBySession(f.key); found {
		t.Fatal("deleted client still found by session")
	}
	if _, found := GetClientBySession(f.otherKey); found {
		t.Fatal("second session of deleted client is still indexed")
	}
	if _, found := GetReservationView(f.reservationID); found {
		t.Fatal("deleted client's reservation is still stored")
	}
	event, err := GetEvent(f.eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	if countID(event.Timeslots[f.slot].Reservations, f.reservationID) != 0 ||
		countID(event.Timeslots[f.slot].Queue, f.reservationID) != 0 {
		t.Fatalf("timeslot still references deleted reservation: %+v", event.Timeslots[f.slot])
	}
}
