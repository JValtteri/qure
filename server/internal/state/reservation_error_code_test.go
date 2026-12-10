package state

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

const codeFingerprint = "0.0.0.0"

func expectReservationCode(t *testing.T, step string, got string, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: ErrorCode expected %q, got %q", step, want, got)
	}
}

// newCodeTestEvent creates an event with one timeslot at 1100 and returns its ID.
func newCodeTestEvent(t *testing.T) crypt.ID {
	t.Helper()
	ResetEvents()
	ResetClients()
	event := EventFromJson(testjson.EventJson)
	eventID, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("creating event: %v", err)
	}
	event.Append(setTimeslot(3), utils.Epoch(1100))
	return eventID
}

func reserveForCodes(sessionKey crypt.Key, email string, size int, eventID crypt.ID, reservationID crypt.ID) string {
	return MakeReservation(
		sessionKey, email, codeFingerprint, crypt.HashFingerprint(codeFingerprint),
		size, eventID, 1100, reservationID,
	).ErrorCode
}

func TestMakeReservationErrorCodes(t *testing.T) {
	eventID := newCodeTestEvent(t)

	expectReservationCode(t, "zero size", reserveForCodes("0", "size@example", 0, eventID, ""), errcode.InvalidSize)
	expectReservationCode(t, "unknown event", reserveForCodes("0", "event@example", 1, "no-such-event", ""), errcode.EventNotFound)
	// The session is checked before the reservation ID is looked up.
	expectReservationCode(t, "unknown reservation without session", reserveForCodes("0", "id@example", 1, eventID, "no-such-id"), errcode.SessionInvalid)

	first := MakeReservation("0", "codes@example", codeFingerprint, crypt.HashFingerprint(codeFingerprint), 1, eventID, 1100, "")
	if first.Error != "" || first.ErrorCode != "" {
		t.Fatalf("first reservation failed: %q (%q)", first.Error, first.ErrorCode)
	}
	expectReservationCode(t, "unknown reservation", reserveForCodes(first.Session, "codes@example", 2, eventID, "no-such-id"), errcode.ReservationNotFound)
	expectReservationCode(t, "same size amend", reserveForCodes(first.Session, "codes@example", 1, eventID, first.Id), errcode.NoChange)
	expectReservationCode(t, "amend without session", reserveForCodes("no-such-session", "codes@example", 2, eventID, first.Id), errcode.SessionInvalid)
	expectReservationCode(t, "registered email without session", reserveForCodes("0", "codes@example", 1, eventID, ""), errcode.ReservationFailed)
}

func TestCancelReservationErrorCodes(t *testing.T) {
	eventID := newCodeTestEvent(t)
	first := MakeReservation("0", "cancel@example", codeFingerprint, crypt.HashFingerprint(codeFingerprint), 1, eventID, 1100, "")
	if first.Error != "" {
		t.Fatalf("first reservation failed: %q", first.Error)
	}
	cancel := func(sessionKey crypt.Key, size int, reservationID crypt.ID) string {
		return CancelReservation(
			sessionKey, "cancel@example", codeFingerprint, crypt.HashFingerprint(codeFingerprint),
			size, eventID, 1100, reservationID,
		).ErrorCode
	}

	expectReservationCode(t, "missing id", cancel(first.Session, 0, ""), errcode.ReservationNotFound)
	expectReservationCode(t, "unknown id", cancel(first.Session, 0, "no-such-id"), errcode.ReservationNotFound)
	expectReservationCode(t, "no session", cancel("no-such-session", 0, first.Id), errcode.SessionInvalid)
	expectReservationCode(t, "success", cancel(first.Session, 0, first.Id), "")
}
