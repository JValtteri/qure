package server

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state"
)


func TestGetEvents(t *testing.T) {
	if _, err := testGetEvents(); err != nil {
		t.Logf("Error in response handler: %v\n", err)
	}
}

func TestGetEvent(t *testing.T) {
	if _, err := testGetEvent(crypt.ID("nothing")); err != nil {
		t.Errorf("Expected: '%s', Got: '%v'\n", "error", err)
	}
}

func TestRegisterUser(t *testing.T) {
	if _, err := testRegisterUser("test@example.com"); err != nil {
		t.Errorf("Error in response handler:\n %v\n", err)
	}
}

func TestRegisterUserTwice(t *testing.T) {
	testRegisterDuplicateUser("double@example.com")
	if _, err := testRegisterDuplicateUser("double@example.com"); err != nil {
		t.Errorf("Error in response handler:\n %v\n", err)
	}
}

func TestResumeSession(t *testing.T) {
	if _, err := testResumeSession("test"); err != nil {
		t.Errorf("Error in response handler:\n %v\n", err)
	}
}

func TestLoginLogout(t *testing.T) {
	_, err := testRegisterUser("login-out@example.com")
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	key, err := testLoginUser("login-out@example.com", "password")
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	_, err = testLogoutUser(crypt.Key(key))
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
}

func TestChangePassword(t *testing.T) {
	// Ensure a clean state
	state.ResetClients()
	state.ResetEvents()
	// Register the user
	user := "change@example.com"
	_, err := testRegisterUser(user)
	if err != nil {
		t.Errorf("Error in response handler:\n %v\n", err)
	}
	key, err := testLoginUser(user, "password")
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	// Change password
	newPass := crypt.Key("new-pass")
	key, err = testChangePassword(user, newPass, crypt.Key(key))
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	// Verify login works with the new password
	key, err = testLoginUser(user, newPass)
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	// Ensure old password no longer works
	key, err = testLoginUser(user, "password")
	if err == nil {
		t.Fatalf("Response handler:\n%v\n", "Login with old password should fail!")
	}
}

func TestEventLifesycle(t *testing.T) {
	setupFirstAdminUser("admin", deterministicKeyGenerator)
	setupFirstAdminUser("admin", deterministicKeyGenerator)	// Nothing should happen on second call
	_, err := state.NewClient("admin", "test-admin@example.com", "adminpasswordexample", false)
	if err != nil {
		t.Fatalf("Error generating test-admin account:\n%v", err)
	}
	sessionKey, err := testLoginAdmin("test-admin@example.com")
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	eventID, err := testMakeEvent(sessionKey)
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	if len(eventID) < 9 {
		t.Fatalf("Unexpected EventID: %v\n", eventID)
	}
	var id string
	var userResSize = 2
	id, err = testReserve(sessionKey, "test-admin@example.com", userResSize, crypt.ID(eventID))
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	// Test Unregistered Reservation and Login
	var tempResSize = 1
	tempResID, err := testReserve("no-key", "anonymous@account.not", tempResSize, crypt.ID(eventID))
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	tempSessionKey, err := testLoginTempUser("anonymous@account.not", crypt.Key(tempResID))
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	newUserSession, err := testRegisterUser("thirduser@example.com")
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	// admins reservations
	_, err = testUserReservations(crypt.Key(sessionKey), crypt.ID(eventID), userResSize)
	if err != nil {
		t.Errorf("Response handler:\n%v\n", err)
	}
	// temp user reservations
	_, err = testUserReservations(crypt.Key(tempSessionKey), crypt.ID(eventID), tempResSize)
	if err != nil {
		t.Errorf("Response handler:\n%v\n", err)
	}
	_, err = testUserReservations(crypt.Key(newUserSession), crypt.ID(eventID), 0)
	if err == nil { // debug
		t.Errorf("This user shouldn't have reservations!\n")
	}
	// Test Increase Reservation
	_, err = testAmendReserve(crypt.ID(id), sessionKey, "test-admin@example.com", 3, crypt.ID(eventID))
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	// Test Reduce Reservation
	_, err = testAmendReserve(crypt.ID(id), sessionKey, "test-admin@example.com", 1, crypt.ID(eventID))
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
	// Cancel Reservation
	_, err = testCancelReserve(crypt.ID(id), sessionKey, "test-admin@example.com", crypt.ID(eventID))
	if err != nil {
		t.Fatalf("Response handler:\n%v\n", err)
	}
}
