package state

import (
	"reflect"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

const (
	ownershipFingerprint = "0.0.0.0"
	ownershipSlot        = utils.Epoch(1100)
	ownershipOtherSlot   = utils.Epoch(2200)
)

// ownershipFixture holds two registered users, each with one reservation, on
// two events. A's event has a second timeslot.
type ownershipFixture struct {
	eventA, eventB crypt.ID
	keyA, keyB     crypt.Key
	clientA        crypt.ID
	clientB        crypt.ID
	resA, resB     crypt.ID
}

func newOwnershipEvent(t *testing.T, dtStart utils.Epoch, slots ...utils.Epoch) crypt.ID {
	t.Helper()
	event := EventFromJson(testjson.EventJson)
	event.DtStart = dtStart
	event.Timeslots = map[utils.Epoch]model.Timeslot{}
	for _, slot := range slots {
		event.Timeslots[slot] = model.Timeslot{Size: 5}
	}
	id, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	return id
}

func newOwnershipUser(t *testing.T, email string) (crypt.ID, crypt.Key) {
	t.Helper()
	client, key, err := NewClientWithSession("guest", email, crypt.Key("password"), crypt.HashFingerprint(ownershipFingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	return client, key
}

func ownershipReserve(t *testing.T, key crypt.Key, email string, size int, eventID crypt.ID) crypt.ID {
	t.Helper()
	res := MakeReservation(key, email, ownershipFingerprint, crypt.HashFingerprint(ownershipFingerprint), size, eventID, ownershipSlot, "")
	if res.Error != "" {
		t.Fatalf("MakeReservation: %v", res.Error)
	}
	return res.Id
}

func setupOwnership(t *testing.T) ownershipFixture {
	t.Helper()
	ResetEvents()
	ResetClients()
	t.Cleanup(func() {
		ResetEvents()
		ResetClients()
	})
	f := ownershipFixture{}
	f.eventA = newOwnershipEvent(t, 2300000001, ownershipSlot, ownershipOtherSlot)
	f.eventB = newOwnershipEvent(t, 2300000002, ownershipSlot)
	f.clientA, f.keyA = newOwnershipUser(t, "owner-a@example.com")
	f.clientB, f.keyB = newOwnershipUser(t, "owner-b@example.com")
	f.resA = ownershipReserve(t, f.keyA, "owner-a@example.com", 2, f.eventA)
	f.resB = ownershipReserve(t, f.keyB, "owner-b@example.com", 1, f.eventB)
	return f
}

type ownershipSnapshot struct {
	Reservations map[crypt.ID]model.ReservationView
	ClientLists  map[crypt.ID][]crypt.ID
	Timeslots    map[string]model.Timeslot
}

func takeOwnershipSnapshot(t *testing.T, f ownershipFixture) ownershipSnapshot {
	t.Helper()
	snap := ownershipSnapshot{
		Reservations: map[crypt.ID]model.ReservationView{},
		ClientLists:  map[crypt.ID][]crypt.ID{},
		Timeslots:    map[string]model.Timeslot{},
	}
	for _, id := range []crypt.ID{f.resA, f.resB} {
		view, found := GetReservationView(id)
		if !found {
			t.Fatalf("reservation %v missing", id)
		}
		snap.Reservations[id] = view
	}
	for _, clientID := range []crypt.ID{f.clientA, f.clientB} {
		ids := []crypt.ID{}
		for _, view := range GetClientReservationViews(clientID) {
			ids = append(ids, view.Id)
		}
		snap.ClientLists[clientID] = ids
	}
	for name, ref := range map[string]struct {
		event crypt.ID
		slot  utils.Epoch
	}{
		"A/1100": {f.eventA, ownershipSlot},
		"A/2200": {f.eventA, ownershipOtherSlot},
		"B/1100": {f.eventB, ownershipSlot},
	} {
		event, err := GetEvent(ref.event, true)
		if err != nil {
			t.Fatalf("GetEvent: %v", err)
		}
		slot := event.Timeslots[ref.slot]
		slot.Reservations = append([]crypt.ID{}, slot.Reservations...)
		slot.Queue = append([]crypt.ID{}, slot.Queue...)
		snap.Timeslots[name] = slot
	}
	return snap
}

func assertOwnershipUnchanged(t *testing.T, f ownershipFixture, before ownershipSnapshot) {
	t.Helper()
	after := takeOwnershipSnapshot(t, f)
	if !reflect.DeepEqual(before, after) {
		t.Errorf("state changed:\nbefore: %+v\nafter:  %+v", before, after)
	}
}

func amendAs(key crypt.Key, size int, eventID crypt.ID, slot utils.Epoch, id crypt.ID) model.ReservationView {
	return MakeReservation(key, "", ownershipFingerprint, crypt.HashFingerprint(ownershipFingerprint), size, eventID, slot, id)
}

func cancelAs(key crypt.Key, eventID crypt.ID, slot utils.Epoch, id crypt.ID) model.ReservationView {
	return CancelReservation(key, ownershipFingerprint, eventID, slot, id)
}

func TestOtherUserCannotAmendReservation(t *testing.T) {
	f := setupOwnership(t)
	before := takeOwnershipSnapshot(t, f)

	res := amendAs(f.keyB, 4, f.eventA, ownershipSlot, f.resA)

	if res.Error == "" || res.ErrorCode != errcode.ReservationNotFound {
		t.Errorf("want %q error, got code %q error %q", errcode.ReservationNotFound, res.ErrorCode, res.Error)
	}
	assertOwnershipUnchanged(t, f, before)
}

func TestOtherUserCannotCancelReservation(t *testing.T) {
	f := setupOwnership(t)
	before := takeOwnershipSnapshot(t, f)

	res := cancelAs(f.keyB, f.eventA, ownershipSlot, f.resA)

	if res.Error == "" || res.ErrorCode != errcode.ReservationNotFound {
		t.Errorf("want %q error, got code %q error %q", errcode.ReservationNotFound, res.ErrorCode, res.Error)
	}
	assertOwnershipUnchanged(t, f, before)
}

// A different timeslot of the same event is a move (see
// move_reservation_test.go); a cancel must still name the stored timeslot.
func TestAmendIntoAnotherEventOrCancelWithMismatchedTimeslotIsRejected(t *testing.T) {
	f := setupOwnership(t)
	before := takeOwnershipSnapshot(t, f)

	cases := map[string]model.ReservationView{
		"amend other event":    amendAs(f.keyA, 3, f.eventB, ownershipSlot, f.resA),
		"amend unknown event":  amendAs(f.keyA, 3, "no-such-event", ownershipSlot, f.resA),
		"cancel other event":   cancelAs(f.keyA, f.eventB, ownershipSlot, f.resA),
		"cancel other slot":    cancelAs(f.keyA, f.eventA, ownershipOtherSlot, f.resA),
	}
	for name, res := range cases {
		if res.Error == "" || res.ErrorCode != errcode.ReservationFailed {
			t.Errorf("%s: want %q error, got code %q error %q", name, errcode.ReservationFailed, res.ErrorCode, res.Error)
		}
	}
	assertOwnershipUnchanged(t, f, before)
}

func TestUnknownAndForeignReservationIDsGetSameError(t *testing.T) {
	f := setupOwnership(t)

	pairs := map[string][2]model.ReservationView{
		"amend": {
			amendAs(f.keyB, 3, f.eventA, ownershipSlot, f.resA),
			amendAs(f.keyB, 3, f.eventA, ownershipSlot, "UNKNOWNID1"),
		},
		"cancel": {
			cancelAs(f.keyB, f.eventA, ownershipSlot, f.resA),
			cancelAs(f.keyB, f.eventA, ownershipSlot, "UNKNOWNID1"),
		},
	}
	for name, pair := range pairs {
		foreign, unknown := pair[0], pair[1]
		if foreign.ErrorCode != errcode.ReservationNotFound {
			t.Errorf("%s: foreign code %q", name, foreign.ErrorCode)
		}
		if foreign.ErrorCode != unknown.ErrorCode || foreign.Error != unknown.Error {
			t.Errorf("%s: foreign (%q, %q) differs from unknown (%q, %q)",
				name, foreign.ErrorCode, foreign.Error, unknown.ErrorCode, unknown.Error)
		}
	}
}

func TestUnauthenticatedAmendAndCancelFailOnSession(t *testing.T) {
	f := setupOwnership(t)
	before := takeOwnershipSnapshot(t, f)

	for _, key := range []crypt.Key{"", "not-a-session"} {
		for _, id := range []crypt.ID{f.resA, "UNKNOWNID1"} {
			amend := amendAs(key, 3, f.eventA, ownershipSlot, id)
			cancel := cancelAs(key, f.eventA, ownershipSlot, id)
			for name, res := range map[string]model.ReservationView{"amend": amend, "cancel": cancel} {
				if res.ErrorCode != errcode.SessionInvalid {
					t.Errorf("%s key %q id %q: want %q, got code %q error %q",
						name, key, id, errcode.SessionInvalid, res.ErrorCode, res.Error)
				}
			}
		}
	}
	assertOwnershipUnchanged(t, f, before)
}

func TestOwnerCanAmendAndCancelOwnReservation(t *testing.T) {
	f := setupOwnership(t)

	res := amendAs(f.keyA, 4, f.eventA, ownershipSlot, f.resA)
	if res.Error != "" || res.Size != 4 || res.Confirmed != 4 {
		t.Fatalf("amend: size %d confirmed %d error %q", res.Size, res.Confirmed, res.Error)
	}
	view, _ := GetReservationView(f.resA)
	if view.Client != f.clientA || view.Size != 4 {
		t.Errorf("stored after amend: %+v", view)
	}

	res = cancelAs(f.keyA, f.eventA, ownershipSlot, f.resA)
	if res.Error != "" {
		t.Fatalf("cancel: %q", res.Error)
	}
	if _, found := GetReservationView(f.resA); found {
		t.Errorf("reservation still stored after cancel")
	}
	for _, view := range GetClientReservationViews(f.clientA) {
		if view.Id == f.resA {
			t.Errorf("reservation still in owner's list after cancel")
		}
	}
}

func TestTemporaryOwnerCanAmendAndCancelOwnReservation(t *testing.T) {
	f := setupOwnership(t)
	email := "anonymous@example.com"
	made := MakeReservation("", email, ownershipFingerprint, crypt.HashFingerprint(ownershipFingerprint), 1, f.eventA, ownershipSlot, "")
	if made.Error != "" || made.Session == "" {
		t.Fatalf("anonymous reservation: session %q error %q", made.Session, made.Error)
	}

	res := amendAs(made.Session, 2, f.eventA, ownershipSlot, made.Id)
	if res.Error != "" || res.Confirmed != 2 {
		t.Fatalf("amend: confirmed %d error %q", res.Confirmed, res.Error)
	}
	res = cancelAs(made.Session, f.eventA, ownershipSlot, made.Id)
	if res.Error != "" {
		t.Fatalf("cancel: %q", res.Error)
	}
	if _, found := GetReservationView(made.Id); found {
		t.Errorf("reservation still stored after cancel")
	}
}
