package server

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

const (
	httpOwnSlot   = utils.Epoch(1100)
	httpOtherSlot = utils.Epoch(2200)
)

type httpOwnership struct {
	eventA, eventB crypt.ID
	keyA, keyB     crypt.Key
	resA           crypt.ID
}

func httpOwnershipEvent(t *testing.T, dtStart utils.Epoch, slots ...utils.Epoch) crypt.ID {
	t.Helper()
	event := state.EventFromJson(testjson.EventJson)
	event.DtStart = dtStart
	event.Timeslots = map[utils.Epoch]model.Timeslot{}
	for _, slot := range slots {
		event.Timeslots[slot] = model.Timeslot{Size: 5}
	}
	id, err := state.CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	return id
}

func httpOwnershipUser(t *testing.T, email string) crypt.Key {
	t.Helper()
	_, key, err := state.NewClientWithSession("guest", email, crypt.Key("password"), crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	return key
}

func ownReserveBody(key crypt.Key, size int, eventID crypt.ID, slot utils.Epoch, id crypt.ID) string {
	return utils.UnloadJSON(ware.ReserveRequest{
		Id:          id,
		SessionKey:  key,
		Fingerprint: "0.0.0.0",
		Size:        size,
		EventID:     eventID,
		Timeslot:    slot,
	})
}

func httpAmend(t *testing.T, key crypt.Key, size int, eventID crypt.ID, slot utils.Epoch, id crypt.ID) ware.ReservationResponse {
	t.Helper()
	return readReservationResponse(t, callHandler(editReservation, "/api/user/amend", ownReserveBody(key, size, eventID, slot, id)))
}

func httpCancel(t *testing.T, key crypt.Key, eventID crypt.ID, slot utils.Epoch, id crypt.ID) ware.ReservationResponse {
	t.Helper()
	return readReservationResponse(t, callHandler(cancelReservation, "/api/user/cancel", ownReserveBody(key, 0, eventID, slot, id)))
}

func setupHTTPOwnership(t *testing.T) httpOwnership {
	t.Helper()
	state.ResetEvents()
	state.ResetClients()
	t.Cleanup(func() {
		state.ResetEvents()
		state.ResetClients()
	})
	f := httpOwnership{
		eventA: httpOwnershipEvent(t, 2300000011, httpOwnSlot, httpOtherSlot),
		eventB: httpOwnershipEvent(t, 2300000012, httpOwnSlot),
		keyA:   httpOwnershipUser(t, "http-owner-a@example.com"),
		keyB:   httpOwnershipUser(t, "http-owner-b@example.com"),
	}
	made := readReservationResponse(t, callHandler(makeReservation, "/api/user/reserve",
		reserveRequest(f.keyA, "http-owner-a@example.com", 2, f.eventA, "")))
	if made.Error != "" {
		t.Fatalf("reserve: %q", made.Error)
	}
	f.resA = made.Id
	return f
}

// assertResAUntouched checks A's reservation and the timeslots of both events.
func assertResAUntouched(t *testing.T, f httpOwnership) {
	t.Helper()
	view, found := state.GetReservationView(f.resA)
	if !found {
		t.Fatalf("A's reservation was removed")
	}
	if view.Size != 2 || view.EventID != f.eventA || view.Timeslot != httpOwnSlot {
		t.Errorf("A's reservation changed: %+v", view)
	}
	ownList := state.GetReservationViewsBySession(f.keyA)
	if len(ownList) != 1 || ownList[0].Id != f.resA {
		t.Errorf("A's list changed: %+v", ownList)
	}
	if list := state.GetReservationViewsBySession(f.keyB); len(list) != 0 {
		t.Errorf("B's list changed: %+v", list)
	}
	eventA, _ := state.GetEvent(f.eventA, true)
	eventB, _ := state.GetEvent(f.eventB, true)
	if slot := eventA.Timeslots[httpOwnSlot]; slot.Reserved != 2 || len(slot.Reservations) != 2 {
		t.Errorf("event A slot changed: %+v", slot)
	}
	if slot := eventA.Timeslots[httpOtherSlot]; slot.Size != 5 || slot.Reserved != 0 || len(slot.Reservations) != 0 || len(slot.Queue) != 0 {
		t.Errorf("event A other slot changed: %+v", slot)
	}
	if slot := eventB.Timeslots[httpOwnSlot]; slot.Size != 5 || slot.Reserved != 0 || len(slot.Reservations) != 0 || len(slot.Queue) != 0 {
		t.Errorf("event B slot changed: %+v", slot)
	}
}

func TestHTTPOtherUserCannotAmendOrCancelReservation(t *testing.T) {
	f := setupHTTPOwnership(t)

	amend := httpAmend(t, f.keyB, 4, f.eventA, httpOwnSlot, f.resA)
	cancel := httpCancel(t, f.keyB, f.eventA, httpOwnSlot, f.resA)

	for name, res := range map[string]ware.ReservationResponse{"amend": amend, "cancel": cancel} {
		if res.Error == "" || res.ErrorCode != errcode.ReservationNotFound {
			t.Errorf("%s: want %q, got code %q error %q", name, errcode.ReservationNotFound, res.ErrorCode, res.Error)
		}
	}
	assertResAUntouched(t, f)
}

func TestHTTPAmendIntoAnotherEventOrCancelInAnotherTimeslotIsRejected(t *testing.T) {
	f := setupHTTPOwnership(t)

	cases := map[string]ware.ReservationResponse{
		"amend other event":     httpAmend(t, f.keyA, 3, f.eventB, httpOwnSlot, f.resA),
		"cancel other event":    httpCancel(t, f.keyA, f.eventB, httpOwnSlot, f.resA),
		"cancel other timeslot": httpCancel(t, f.keyA, f.eventA, httpOtherSlot, f.resA),
	}
	for name, res := range cases {
		if res.Error == "" || res.ErrorCode != errcode.ReservationFailed {
			t.Errorf("%s: want %q, got code %q error %q", name, errcode.ReservationFailed, res.ErrorCode, res.Error)
		}
	}
	assertResAUntouched(t, f)
}

func TestHTTPUnknownAndForeignReservationGetSameError(t *testing.T) {
	f := setupHTTPOwnership(t)

	foreign := httpAmend(t, f.keyB, 3, f.eventA, httpOwnSlot, f.resA)
	unknown := httpAmend(t, f.keyB, 3, f.eventA, httpOwnSlot, "UNKNOWNID1")
	if foreign.ErrorCode != unknown.ErrorCode || foreign.Error != unknown.Error {
		t.Errorf("amend: foreign (%q, %q) differs from unknown (%q, %q)", foreign.ErrorCode, foreign.Error, unknown.ErrorCode, unknown.Error)
	}
	foreign = httpCancel(t, f.keyB, f.eventA, httpOwnSlot, f.resA)
	unknown = httpCancel(t, f.keyB, f.eventA, httpOwnSlot, "UNKNOWNID1")
	if foreign.ErrorCode != unknown.ErrorCode || foreign.Error != unknown.Error {
		t.Errorf("cancel: foreign (%q, %q) differs from unknown (%q, %q)", foreign.ErrorCode, foreign.Error, unknown.ErrorCode, unknown.Error)
	}
}

func TestHTTPUnauthenticatedAmendAndCancelFailOnSession(t *testing.T) {
	f := setupHTTPOwnership(t)

	for _, id := range []crypt.ID{f.resA, "UNKNOWNID1"} {
		amend := httpAmend(t, "not-a-session", 3, f.eventA, httpOwnSlot, id)
		cancel := httpCancel(t, "not-a-session", f.eventA, httpOwnSlot, id)
		for name, res := range map[string]ware.ReservationResponse{"amend": amend, "cancel": cancel} {
			if res.ErrorCode != errcode.SessionInvalid {
				t.Errorf("%s id %q: want %q, got code %q error %q", name, id, errcode.SessionInvalid, res.ErrorCode, res.Error)
			}
		}
	}
	assertResAUntouched(t, f)
}

func TestHTTPOwnerCanAmendAndCancel(t *testing.T) {
	f := setupHTTPOwnership(t)

	amend := httpAmend(t, f.keyA, 3, f.eventA, httpOwnSlot, f.resA)
	if amend.Error != "" || amend.Confirmed != 3 {
		t.Fatalf("amend: confirmed %d error %q", amend.Confirmed, amend.Error)
	}
	cancel := httpCancel(t, f.keyA, f.eventA, httpOwnSlot, f.resA)
	if cancel.Error != "" {
		t.Fatalf("cancel: %q", cancel.Error)
	}
	if _, found := state.GetReservationView(f.resA); found {
		t.Errorf("reservation still stored after cancel")
	}
}

func TestHTTPTemporaryOwnerCanAmendAndCancel(t *testing.T) {
	f := setupHTTPOwnership(t)
	response := callHandler(makeReservation, "/api/user/reserve",
		reserveRequest("", "http-anonymous@example.com", 1, f.eventA, ""))
	made := readReservationResponse(t, response)
	made.Session = crypt.Key(sessionCookieOf(t, response).Value)
	if made.Error != "" || made.Session == "" {
		t.Fatalf("anonymous reserve: session %q error %q", made.Session, made.Error)
	}

	amend := httpAmend(t, made.Session, 2, f.eventA, httpOwnSlot, made.Id)
	if amend.Error != "" || amend.Confirmed != 2 {
		t.Fatalf("amend: confirmed %d error %q", amend.Confirmed, amend.Error)
	}
	cancel := httpCancel(t, made.Session, f.eventA, httpOwnSlot, made.Id)
	if cancel.Error != "" {
		t.Fatalf("cancel: %q", cancel.Error)
	}
}

func TestHTTPAmendToAnotherTimeslotMovesTheReservation(t *testing.T) {
	f := setupHTTPOwnership(t)

	moved := httpAmend(t, f.keyA, 3, f.eventA, httpOtherSlot, f.resA)
	if moved.Error != "" || moved.Id != f.resA || moved.Timeslot != httpOtherSlot || moved.Confirmed != 3 {
		t.Fatalf("move: %+v", moved)
	}
	eventA, _ := state.GetEvent(f.eventA, true)
	if slot := eventA.Timeslots[httpOwnSlot]; slot.Reserved != 0 || len(slot.Reservations) != 0 {
		t.Errorf("old timeslot still holds seats: %+v", slot)
	}
	if slot := eventA.Timeslots[httpOtherSlot]; slot.Reserved != 3 || len(slot.Reservations) != 3 {
		t.Errorf("new timeslot: %+v", slot)
	}
}
