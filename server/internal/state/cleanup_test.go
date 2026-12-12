package state

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/saveload"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

// Deleting an account must clear every index that can find the user, including
// reservation indexes and the owning event's timeslot references.
func TestRemoveClientClearsReservationIndexes(t *testing.T) {
	resetReservationState(t)
	const slot utils.Epoch = 1100
	eventID := setupReservationEvent(t, 2, slot)

	email := "delete-account@example.com"
	key := setupReservationClient(t, email)
	res := MakeReservation(key, email, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 1, eventID, slot, "")
	if res.Error != "" {
		t.Fatalf("MakeReservation: %s", res.Error)
	}
	client, found := GetClientByEmail(email)
	if !found {
		t.Fatal("client not found before removal")
	}

	otherEmail := "delete-account-other@example.com"
	otherKey := setupReservationClient(t, otherEmail)
	other := MakeReservation(otherKey, otherEmail, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 1, eventID, slot, "")
	if other.Error != "" {
		t.Fatalf("second MakeReservation: %s", other.Error)
	}

	if err := RemoveClient(client.Id); err != nil {
		t.Fatalf("RemoveClient: %v", err)
	}
	if _, found := GetClientByEmail(email); found {
		t.Fatal("deleted client still found by email")
	}
	if _, found := GetClientByID(client.Id); found {
		t.Fatal("deleted client still found by ID")
	}
	if _, found := GetClientBySession(key); found {
		t.Fatal("deleted client still found by session")
	}
	if _, found := GetReservationView(res.Id); found {
		t.Fatal("deleted client's reservation still found")
	}
	if stored, found := reservations.ByEmail[email]; found && stored != nil && stored.Id == res.Id {
		t.Fatal("deleted client's email still indexed in reservations")
	}
	if views := GetClientReservationViews(client.Id); len(views) != 0 {
		t.Fatalf("deleted client still has reservation views: %+v", views)
	}

	event, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	if countID(event.Timeslots[slot].Reservations, res.Id) != 0 || countID(event.Timeslots[slot].Queue, res.Id) != 0 {
		t.Fatalf("timeslot still references deleted reservation: %+v", event.Timeslots[slot])
	}

	// The queue must advance into the freed slot after the account is deleted.
	listed, err := GetEventReservations(eventID)
	if err != nil {
		t.Fatalf("GetEventReservations: %v", err)
	}
	if len(listed) != 1 || listed[0].Id != other.Id || listed[0].Confirmed != 1 {
		t.Fatalf("remaining reservation was not promoted: %+v", listed)
	}
}

// A client may hold several reservations in the same event, including queued
// ones. Deleting the account must remove every one of them, not just the first
// or the index that happens to be referenced by email.
func TestRemoveClientClearsAllOfItsReservations(t *testing.T) {
	resetReservationState(t)
	const slot utils.Epoch = 1100
	eventID := setupReservationEvent(t, 2, slot)

	email := "delete-multiple@example.com"
	key := setupReservationClient(t, email)
	first := MakeReservation(key, email, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 2, eventID, slot, "")
	if first.Error != "" {
		t.Fatalf("first reservation: %s", first.Error)
	}
	second := MakeReservation(key, email, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 1, eventID, slot, "")
	if second.Error != "" || second.Confirmed != 0 {
		t.Fatalf("second reservation should be queued: %+v", second)
	}

	otherEmail := "delete-multiple-other@example.com"
	otherKey := setupReservationClient(t, otherEmail)
	other := MakeReservation(otherKey, otherEmail, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 1, eventID, slot, "")
	if other.Error != "" || other.Confirmed != 0 {
		t.Fatalf("other reservation should be queued: %+v", other)
	}

	client, found := GetClientByEmail(email)
	if !found {
		t.Fatal("client not found before removal")
	}
	if err := RemoveClient(client.Id); err != nil {
		t.Fatalf("RemoveClient: %v", err)
	}

	for _, res := range []model.ReservationView{first, second} {
		if _, found := GetReservationView(res.Id); found {
			t.Fatalf("deleted client's reservation %v still found", res.Id)
		}
	}
	if stored, found := reservations.ByEmail[email]; found {
		t.Fatalf("deleted client's email still indexed in reservations: %+v", stored)
	}

	event, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	for _, id := range []crypt.ID{first.Id, second.Id} {
		if countID(event.Timeslots[slot].Reservations, id) != 0 || countID(event.Timeslots[slot].Queue, id) != 0 {
			t.Fatalf("timeslot still references deleted reservation %v: %+v", id, event.Timeslots[slot])
		}
	}

	// The other client's queued reservation must advance into a freed slot.
	listed, err := GetEventReservations(eventID)
	if err != nil {
		t.Fatalf("GetEventReservations: %v", err)
	}
	if len(listed) != 1 || listed[0].Id != other.Id || listed[0].Confirmed != 1 {
		t.Fatalf("remaining reservation was not promoted: %+v", listed)
	}
}

// Reservations left behind by an already-removed client must not survive a
// reload, and their ids must be gone from the stored event timeslots too.
func TestLoadRemovesReservationsForDeletedClient(t *testing.T) {
	resetReservationState(t)
	const slot utils.Epoch = 1100
	eventID := setupReservationEvent(t, 2, slot)

	email := "load-deleted@example.com"
	key := setupReservationClient(t, email)
	res := MakeReservation(key, email, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 2, eventID, slot, "")
	if res.Error != "" {
		t.Fatalf("MakeReservation: %s", res.Error)
	}
	client, found := GetClientByEmail(email)
	if !found {
		t.Fatal("client not found before removal")
	}

	first := filepath.Join(t.TempDir(), "db.gob")
	Save(first)
	store, err := saveload.LoadGob(first)
	if err != nil {
		t.Fatalf("LoadGob: %v", err)
	}
	// Simulate a persisted snapshot where the client was deleted but its
	// reservation was not (for example, data written by an older version).
	delete(store.Clients, client.Id)

	var encoded bytes.Buffer
	if err := saveload.EncodeGob(&encoded, store.Clients, store.Events, store.Reservations, store.FingerprintSecret, store.Settings); err != nil {
		t.Fatalf("EncodeGob: %v", err)
	}
	second := filepath.Join(t.TempDir(), "db-deleted-client.gob")
	if err := saveload.WriteGobFile(second, encoded.Bytes()); err != nil {
		t.Fatalf("WriteGobFile: %v", err)
	}

	ResetEvents()
	ResetClients()
	ResetReservations()
	Load(second)

	if _, found := GetClientByID(client.Id); found {
		t.Fatal("deleted client was restored by the load")
	}
	if _, found := GetReservationView(res.Id); found {
		t.Fatal("deleted client's reservation was restored by the load")
	}
	if stored, found := reservations.ByEmail[email]; found {
		t.Fatalf("deleted client's email was re-indexed by the load: %+v", stored)
	}

	event, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	if countID(event.Timeslots[slot].Reservations, res.Id) != 0 || countID(event.Timeslots[slot].Queue, res.Id) != 0 {
		t.Fatalf("loaded event still references deleted reservation: %+v", event.Timeslots[slot])
	}
}

// Deleting an event must not leave reservations pointing at that event.
func TestRemoveEventClearsReservationReferences(t *testing.T) {
	resetReservationState(t)
	const deletedSlot utils.Epoch = 1100
	const retainedSlot utils.Epoch = 2200
	deletedEventID := setupReservationEvent(t, 2, deletedSlot)

	retained := EventFromJson(testjson.EventJson)
	retained.DtStart = 5000
	retained.Timeslots[retainedSlot] = model.Timeslot{Size: 2}
	retainedEventID, err := CreateEvent(retained)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}

	email := "delete-event@example.com"
	key := setupReservationClient(t, email)
	deletedRes := MakeReservation(key, email, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 2, deletedEventID, deletedSlot, "")
	if deletedRes.Error != "" {
		t.Fatalf("deleted event reservation: %s", deletedRes.Error)
	}
	retainedRes := MakeReservation(key, email, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 1, retainedEventID, retainedSlot, "")
	if retainedRes.Error != "" {
		t.Fatalf("retained event reservation: %s", retainedRes.Error)
	}

	queuedEmail := "delete-event-queued@example.com"
	queuedKey := setupReservationClient(t, queuedEmail)
	queued := MakeReservation(queuedKey, queuedEmail, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 1, deletedEventID, deletedSlot, "")
	if queued.Error != "" {
		t.Fatalf("queued reservation: %s", queued.Error)
	}

	if !RemoveEvent(deletedEventID) {
		t.Fatal("RemoveEvent failed")
	}
	if _, err := GetEvent(deletedEventID, true); err == nil {
		t.Fatal("deleted event is still readable")
	}
	if _, found := GetReservationView(deletedRes.Id); found {
		t.Fatal("confirmed reservation still points at deleted event")
	}
	if _, found := GetReservationView(queued.Id); found {
		t.Fatal("queued reservation still points at deleted event")
	}
	if _, err := GetEventReservations(deletedEventID); err == nil {
		t.Fatal("deleted event still returns reservations")
	}
	if stored, found := reservations.ByEmail[email]; !found || stored == nil || stored.Id != retainedRes.Id {
		t.Fatalf("email index does not point at the retained reservation: %+v", stored)
	}
	if stored, found := reservations.ByEmail[queuedEmail]; found {
		t.Fatalf("queued client's email still indexed after event removal: %+v", stored)
	}

	client, found := GetClientByEmail(email)
	if !found {
		t.Fatal("client not found")
	}
	views := GetClientReservationViews(client.Id)
	if len(views) != 1 || views[0].Id != retainedRes.Id || views[0].EventID != retainedEventID {
		t.Fatalf("client has stale reservations after event removal: %+v", views)
	}
	if _, found := GetReservationView(retainedRes.Id); !found {
		t.Fatal("reservation for the retained event was removed")
	}
}
