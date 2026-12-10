package server

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/utils"
)

const anonymousEmail = "anonymous-booker@example.com"
const chosenPassword = crypt.Key("chosen-password")

type anonymousBooking struct {
	eventID crypt.ID
	id      crypt.ID
	key     crypt.Key
}

// bookAnonymously makes a reservation without a session, as the booking form
// does for a visitor who is not logged in.
func bookAnonymously(t *testing.T) anonymousBooking {
	t.Helper()
	resetCookieTestState(t)
	eventID := httpOwnershipEvent(t, 2300000041, httpOwnSlot)
	made, key := postAPISession[ware.ReservationResponse](t, makeReservation,
		reserveRequest("", anonymousEmail, 1, eventID, ""))
	if made.Error != "" || made.Id == "" || key == "" {
		t.Fatalf("anonymous reserve: id %q key %q error %q", made.Id, key, made.Error)
	}
	return anonymousBooking{eventID: eventID, id: made.Id, key: key}
}

// setPassword changes the password through the user's password-change flow
// and returns the rotated session key.
func setPassword(t *testing.T, key crypt.Key, current crypt.Key, newPassword crypt.Key) (ware.PasswordChangeResponse, crypt.Key) {
	t.Helper()
	return postAPISession[ware.PasswordChangeResponse](t, changePassword, utils.UnloadJSON(ware.PasswordChangeRequest{
		User:        anonymousEmail,
		SessionKey:  key,
		Fingerprint: "0.0.0.0",
		HashPrint:   crypt.GenerateHash("0.0.0.0"),
		Password:    current,
		NewPassword: newPassword,
	}))
}

func canLogIn(t *testing.T, password crypt.Key) bool {
	t.Helper()
	auth := postAPI[ware.Authentication](t, loginUser, loginBody(anonymousEmail, password))
	return auth.Authenticated
}

func TestAnonymousBookerSetsPasswordWithReservationID(t *testing.T) {
	booking := bookAnonymously(t)

	changed, newKey := setPassword(t, booking.key, crypt.Key(booking.id), chosenPassword)

	if !changed.Success {
		t.Fatalf("password change with the reservation ID failed: %q (%q)", changed.Error, changed.ErrorCode)
	}
	if newKey == "" || newKey == booking.key {
		t.Errorf("password change did not rotate the session cookie: %q", newKey)
	}
	if !canLogIn(t, chosenPassword) {
		t.Errorf("cannot log in with the chosen password")
	}
	if canLogIn(t, crypt.Key(booking.id)) {
		t.Errorf("the reservation ID still works as the password")
	}
}

func TestAnonymousBookerWhoSkipsLogsInWithReservationID(t *testing.T) {
	booking := bookAnonymously(t)

	if !canLogIn(t, crypt.Key(booking.id)) {
		t.Errorf("cannot log in with the reservation ID")
	}
}

func TestAnonymousBookerPasswordChangeRejectsWrongCurrentPassword(t *testing.T) {
	booking := bookAnonymously(t)

	changed, newKey := setPassword(t, booking.key, "not-the-reservation-id", chosenPassword)

	if changed.Success || newKey != "" {
		t.Errorf("password change succeeded without the reservation ID")
	}
	if !canLogIn(t, crypt.Key(booking.id)) {
		t.Errorf("a failed change broke the reservation ID password")
	}
}

func TestAmendAfterSettingPasswordKeepsChosenPassword(t *testing.T) {
	booking := bookAnonymously(t)
	_, key := setPassword(t, booking.key, crypt.Key(booking.id), chosenPassword)

	amend := httpAmend(t, key, 2, booking.eventID, httpOwnSlot, booking.id)
	if amend.Error != "" || amend.Confirmed != 2 {
		t.Fatalf("amend: confirmed %d error %q", amend.Confirmed, amend.Error)
	}

	if !canLogIn(t, chosenPassword) {
		t.Errorf("amend reset the chosen password")
	}
	if canLogIn(t, crypt.Key(booking.id)) {
		t.Errorf("amend made the reservation ID the password again")
	}
}

// The reservation ID becomes the password only when the temporary account is
// created, so another booking made in the same session keeps the password.
func TestNewReservationAfterSettingPasswordKeepsChosenPassword(t *testing.T) {
	booking := bookAnonymously(t)
	_, key := setPassword(t, booking.key, crypt.Key(booking.id), chosenPassword)
	second := httpOwnershipEvent(t, 2300000042, httpOwnSlot)

	made := postAPI[ware.ReservationResponse](t, makeReservation,
		reserveRequest(key, anonymousEmail, 1, second, ""))
	if made.Error != "" || made.Id == "" {
		t.Fatalf("second reservation: %q", made.Error)
	}

	if !canLogIn(t, chosenPassword) {
		t.Errorf("a new reservation reset the chosen password")
	}
	if canLogIn(t, crypt.Key(made.Id)) {
		t.Errorf("the new reservation's ID became the password")
	}
}

func TestSecondReservationKeepsFirstReservationIDAsPassword(t *testing.T) {
	booking := bookAnonymously(t)
	second := httpOwnershipEvent(t, 2300000043, httpOwnSlot)

	made := postAPI[ware.ReservationResponse](t, makeReservation,
		reserveRequest(booking.key, anonymousEmail, 1, second, ""))
	if made.Error != "" {
		t.Fatalf("second reservation: %q", made.Error)
	}

	if !canLogIn(t, crypt.Key(booking.id)) {
		t.Errorf("the first reservation ID no longer works as the password")
	}
}
