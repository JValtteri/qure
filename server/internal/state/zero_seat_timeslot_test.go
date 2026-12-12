package state

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

const closedSlot = utils.Epoch(1100)

// newZeroSeatTestEvent creates an event with one timeslot of the given size at
// closedSlot and returns its ID.
func newZeroSeatTestEvent(t *testing.T, size int) crypt.ID {
	t.Helper()
	ResetEvents()
	ResetClients()
	t.Cleanup(func() {
		ResetEvents()
		ResetClients()
	})
	event := EventFromJson(testjson.EventJson)
	event.Append(setTimeslot(size), closedSlot)
	eventID, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("creating event: %v", err)
	}
	return eventID
}

func reserveSlot(sessionKey crypt.Key, email string, size int, eventID crypt.ID, reservationID crypt.ID) string {
	return MakeReservation(
		sessionKey, email, codeFingerprint, crypt.HashFingerprint(codeFingerprint),
		size, eventID, closedSlot, reservationID,
	).ErrorCode
}

func storedSlot(t *testing.T, eventID crypt.ID) (size int, reserved int, queued int) {
	t.Helper()
	event, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	slot := event.Timeslots[closedSlot]
	return slot.Size, len(slot.Reservations), len(slot.Queue)
}

func TestBookingAClosedTimeslotIsRefused(t *testing.T) {
	eventID := newZeroSeatTestEvent(t, 0)

	expectReservationCode(t, "anonymous booking", reserveSlot("0", "guest@example", 1, eventID, ""), errcode.TimeslotClosed)
	if _, found := GetClientByEmail("guest@example"); found {
		t.Error("a refused anonymous booking must not leave a temporary account behind")
	}
	if _, reserved, queued := storedSlot(t, eventID); reserved != 0 || queued != 0 {
		t.Errorf("a closed timeslot must hold nothing, got %d reserved and %d queued", reserved, queued)
	}
}

// An admin can close a timeslot that already holds reservations. Those
// reservations stay, can still be reduced or cancelled, but nothing new gets in.
func TestClosingATimeslotKeepsItsReservations(t *testing.T) {
	eventID := newZeroSeatTestEvent(t, 3)
	first := MakeReservation("0", "first@example", codeFingerprint, crypt.HashFingerprint(codeFingerprint), 2, eventID, closedSlot, "")
	if first.ErrorCode != "" {
		t.Fatalf("first reservation failed: %q", first.Error)
	}

	edit, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	// The editor sends only the sizes, never the reservation lists.
	edit.Timeslots = map[utils.Epoch]model.Timeslot{closedSlot: {Size: 0}}
	if _, err := EditEvent(edit); err != nil {
		t.Fatalf("EditEvent: %v", err)
	}

	if size, reserved, _ := storedSlot(t, eventID); size != 0 || reserved != 2 {
		t.Fatalf("closing the slot must keep its reservations: size %d, reserved %d", size, reserved)
	}
	if view, found := GetReservationView(first.Id); !found || view.Confirmed != 2 {
		t.Fatalf("the existing reservation must stay confirmed, got %+v (found %v)", view, found)
	}

	expectReservationCode(t, "new booking", reserveSlot("0", "second@example", 1, eventID, ""), errcode.TimeslotClosed)
	expectReservationCode(t, "amend up", reserveSlot(first.Session, "first@example", 3, eventID, first.Id), errcode.TimeslotClosed)
	if _, reserved, queued := storedSlot(t, eventID); reserved != 2 || queued != 0 {
		t.Fatalf("refused requests must not change the slot: %d reserved, %d queued", reserved, queued)
	}

	expectReservationCode(t, "amend down", reserveSlot(first.Session, "first@example", 1, eventID, first.Id), "")
	if _, reserved, _ := storedSlot(t, eventID); reserved != 1 {
		t.Fatalf("reducing a reservation in a closed slot must free its seat, got %d reserved", reserved)
	}
	cancelled := CancelReservation(first.Session, codeFingerprint, eventID, closedSlot, first.Id)
	if cancelled.ErrorCode != "" {
		t.Fatalf("cancelling in a closed slot failed: %q", cancelled.Error)
	}
	if _, reserved, _ := storedSlot(t, eventID); reserved != 0 {
		t.Fatalf("cancelling must empty the slot, got %d reserved", reserved)
	}
}

// Lowering a timeslot below the seats it already holds leaves no free seats:
// a new booking queues instead of taking seats from the existing ones.
func TestLoweredTimeslotQueuesNewBookings(t *testing.T) {
	eventID := newZeroSeatTestEvent(t, 3)
	if code := reserveSlot("0", "first@example", 2, eventID, ""); code != "" {
		t.Fatalf("first reservation failed: %q", code)
	}
	edit, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	edit.Timeslots = map[utils.Epoch]model.Timeslot{closedSlot: {Size: 1}}
	if _, err := EditEvent(edit); err != nil {
		t.Fatalf("EditEvent: %v", err)
	}

	second := MakeReservation("0", "second@example", codeFingerprint, crypt.HashFingerprint(codeFingerprint), 1, eventID, closedSlot, "")
	if second.ErrorCode != "" || second.Confirmed != 0 {
		t.Fatalf("expected the booking to queue, got confirmed %d (%q)", second.Confirmed, second.Error)
	}
	if _, reserved, queued := storedSlot(t, eventID); reserved != 2 || queued != 1 {
		t.Fatalf("expected 2 reserved and 1 queued, got %d and %d", reserved, queued)
	}
}
