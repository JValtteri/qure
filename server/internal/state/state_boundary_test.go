package state

import "testing"

// Exported state getters are the only safe boundary to shared data. A caller
// must not be able to change the stored event through a returned value.
func TestStateEventGetterReturnsDeepCopy(t *testing.T) {
	ResetEvents()
	t.Cleanup(ResetEvents)

	event := EventFromJson([]byte(`{"Name":"E","ShortDescription":"","LongDescription":"","Draft":false,"DtStart":1000,"DtEnd":2000,"StaffSlots":0,"Staff":0,"Timeslots":{"1000":{"Size":2,"Reserved":0,"Reservations":[],"Queue":[]}}}`))
	id, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}

	first, err := GetEvent(id, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	slot := first.Timeslots[1000]
	slot.Reservations = append(slot.Reservations, "r1")
	first.Timeslots[1000] = slot
	first.Name = "mutated"

	stored, err := GetEvent(id, true)
	if err != nil {
		t.Fatalf("GetEvent after mutation: %v", err)
	}
	if got := len(stored.Timeslots[1000].Reservations); got != 0 {
		t.Fatalf("returned event shares timeslot data with stored event: %+v", stored.Timeslots[1000])
	}
	if stored.Name == "mutated" {
		t.Fatalf("returned event shares scalar data with stored event")
	}
}

// Reservation replies are small views: callers get the event fields they need
// without a copy of the stored event's timeslot map or a live reservation.
func TestStateReservationRepliesAreViews(t *testing.T) {
	eventID, res := setupEventWithReservation(t)

	listed, err := GetEventReservations(eventID)
	if err != nil {
		t.Fatalf("GetEventReservations: %v", err)
	}
	if len(listed) != 1 || listed[0].Id != res.Id || listed[0].EventID != eventID {
		t.Fatalf("event reservations are not views: %+v", listed)
	}

	single, found := GetReservationView(res.Id)
	if !found || single.Id != res.Id || single.EventID != eventID {
		t.Fatalf("reservation view not found: %+v, found=%v", single, found)
	}
}

// A cloned client must not expose the stored event through a reservation's
// Event pointer.
func TestStateClientGetterDoesNotExposeStoredEvent(t *testing.T) {
	eventID, res := setupEventWithReservation(t)

	client, found := GetClientByID(res.Client)
	if !found || len(client.Reservations) == 0 || client.Reservations[0].Event == nil {
		t.Fatalf("client clone has no reservation event: %+v", client)
	}
	client.Reservations[0].Event.Name = "mutated"
	slot := client.Reservations[0].Event.Timeslots[1100]
	slot.Size = 99
	client.Reservations[0].Event.Timeslots[1100] = slot

	stored, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	if stored.Name == "mutated" {
		t.Fatalf("client clone exposed the stored event name")
	}
	if got := stored.Timeslots[1100].Size; got != 4 {
		t.Fatalf("client clone exposed stored timeslots: size=%v", got)
	}
}
