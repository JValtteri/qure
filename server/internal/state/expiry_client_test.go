package state

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

const tempFingerprint = "0.0.0.0"

// bookAsGuest books one seat without a session, which creates a temporary
// account, and sets that account's expiry.
func bookAsGuest(t *testing.T, email string, eventID crypt.ID, slot, expires utils.Epoch) model.ReservationView {
	t.Helper()
	res := MakeReservation("0", email, tempFingerprint, crypt.HashFingerprint(tempFingerprint), 1, eventID, slot, "")
	if res.Error != "" {
		t.Fatalf("MakeReservation(%s): %s", email, res.Error)
	}
	setClientExpiry(t, email, expires)
	return res
}

func setClientExpiry(t *testing.T, email string, expires utils.Epoch) {
	t.Helper()
	defer lockClientsWrite()()
	client, found := getClientByEmailLocked(email)
	if !found {
		t.Fatalf("no client for %s", email)
	}
	client.ExpiresDt = expires
}

func TestExpiredTemporaryAccountWithoutReservationsIsRemoved(t *testing.T) {
	resetExpiryState(t, testRetention)
	const slot, expires utils.Epoch = 1000, 2000
	eventID := setupExpiryEvent(t, "guest", 1000, 1000000, slot, 900000)
	const email = "guest@example.com"
	res := bookAsGuest(t, email, eventID, slot, expires)

	removed := RemoveExpired(slot + testRetention + 1)

	if removed.Reservations != 1 || removed.Clients != 1 {
		t.Fatalf("removed counts: %+v", removed)
	}
	if ClientEmailExists(email) {
		t.Fatal("expired temporary account still stored")
	}
	if _, err := ResumeSession(res.Session, tempFingerprint); err == nil {
		t.Fatal("removed account can still resume its session")
	}
	if again := MakeReservation("0", email, tempFingerprint, crypt.HashFingerprint(tempFingerprint), 1, eventID, 900000, ""); again.Error != "" {
		t.Fatalf("email not free to book again: %s", again.Error)
	}
}

func TestExpiredTemporaryAccountWithUnexpiredReservationIsKept(t *testing.T) {
	resetExpiryState(t, testRetention)
	const slot, expires utils.Epoch = 50000, 2000
	eventID := setupExpiryEvent(t, "later", 1000, 1000000, slot)
	const email = "holder@example.com"
	res := bookAsGuest(t, email, eventID, slot, expires)

	if removed := RemoveExpired(expires + 1); removed.Clients != 0 {
		t.Fatalf("removed an account that holds a reservation: %+v", removed)
	}
	if !ClientEmailExists(email) {
		t.Fatal("account with an unexpired reservation was removed")
	}
	if _, found := GetReservationView(res.Id); !found {
		t.Fatal("unexpired reservation was removed")
	}
}

func TestTemporaryAccountExactlyAtExpiryIsKept(t *testing.T) {
	resetExpiryState(t, testRetention)
	const slot, expires utils.Epoch = 1000, 9000
	eventID := setupExpiryEvent(t, "boundary guest", 1000, 1000000, slot)
	const email = "boundary-guest@example.com"
	bookAsGuest(t, email, eventID, slot, expires)

	if removed := RemoveExpired(expires); removed.Reservations != 1 || removed.Clients != 0 {
		t.Fatalf("removed counts at the account expiry time: %+v", removed)
	}
	if !ClientEmailExists(email) {
		t.Fatal("temporary account removed exactly at its expiry time")
	}
	if removed := RemoveExpired(expires + 1); removed.Clients != 1 {
		t.Fatalf("removed counts after the account expiry time: %+v", removed)
	}
}

// Expiry removes only guest-role temporary accounts. A normal account, or a
// temporary one an admin has made staff or admin, is kept even with an
// expiry in the past.
func TestExpiryNeverRemovesNormalStaffOrAdminAccounts(t *testing.T) {
	resetExpiryState(t, testRetention)
	for _, role := range []string{"guest", "staff", "admin"} {
		email := role + "-normal@example.com"
		if _, err := NewClient(role, email, crypt.Key("password"), false); err != nil {
			t.Fatalf("NewClient(%s): %v", role, err)
		}
		setClientExpiry(t, email, 0)
	}
	eventID := setupExpiryEvent(t, "promoted", 1000, 1000000, 1000)
	for _, role := range []string{"staff", "admin"} {
		email := role + "-temporary@example.com"
		bookAsGuest(t, email, eventID, 1000, 0)
		client, _ := GetClientByEmail(email)
		if err := ChangeClientRole(client.Id, role); err != nil {
			t.Fatalf("ChangeClientRole: %v", err)
		}
	}

	if removed := RemoveExpired(1000 + testRetention + 1); removed.Clients != 0 {
		t.Fatalf("removed counts: %+v", removed)
	}
	for _, email := range []string{"guest-normal@example.com", "staff-normal@example.com",
		"admin-normal@example.com", "staff-temporary@example.com", "admin-temporary@example.com"} {
		if !ClientEmailExists(email) {
			t.Errorf("%s was removed by expiry", email)
		}
	}
}

// A removed temporary account leaves nothing behind: no session, no email
// index entry and no staff sign-up.
func TestRemovedTemporaryAccountLeavesNoIndexesOrSignups(t *testing.T) {
	resetExpiryState(t, testRetention)
	const slot, expires utils.Epoch = 1000, 2000
	eventID := setupExpiryEvent(t, "signed up", 1000, 1000000, slot)
	const email = "signup-guest@example.com"
	res := bookAsGuest(t, email, eventID, slot, expires)
	client, _ := GetClientByEmail(email)
	if _, err := StaffSignup(eventID, client.Id, true); err != nil {
		t.Fatalf("StaffSignup: %v", err)
	}

	if removed := RemoveExpired(slot + testRetention + 1); removed.Clients != 1 {
		t.Fatalf("removed counts: %+v", removed)
	}
	event, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	if event.HasStaffMember(client.Id) || event.Staff != 0 {
		t.Fatalf("staff sign-up survived: %v (count %d)", event.StaffMembers, event.Staff)
	}
	if _, found := GetClientBySession(res.Session); found {
		t.Fatal("session index still points at the removed account")
	}
	if _, found := GetClientByID(client.Id); found {
		t.Fatal("ID index still holds the removed account")
	}
	if indexed, found := reservations.ByEmail[email]; found && indexed != nil {
		t.Fatalf("reservation email index still points at %v", indexed.Id)
	}
}
