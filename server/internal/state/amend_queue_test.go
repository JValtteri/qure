package state

import "testing"

// Reducing a queued reservation must drop only its own queue entries, and
// keep the rest of the queue in order.
func TestReducingAQueuedReservationKeepsTheRestOfTheQueue(t *testing.T) {
	f := newMoveFixture(t)
	holder := setupReservationClient(t, "q-holder@example.com")
	early := setupReservationClient(t, "q-early@example.com")
	reducer := setupReservationClient(t, "q-reducer@example.com")
	mustBook(t, holder, "q-holder@example.com", 1, f.eventID, f.tiny)
	first := mustBook(t, early, "q-early@example.com", 1, f.eventID, f.tiny)
	reduced := mustBook(t, reducer, "q-reducer@example.com", 3, f.eventID, f.tiny)

	if reply := book(reducer, "", 1, f.eventID, f.tiny, reduced.Id); reply.ErrorCode != "" {
		t.Fatalf("reduce: %s", reply.Error)
	}
	slot := f.slot(t, f.tiny)
	if len(slot.Queue) != 2 || slot.Queue[0] != first.Id || slot.Queue[1] != reduced.Id {
		t.Errorf("queue after the reduction: %v, want [%v %v]", slot.Queue, first.Id, reduced.Id)
	}
}

// Reducing confirmed seats promotes the queue; Reserved must count the
// promoted seats too.
func TestReducingConfirmedSeatsKeepsReservedInSync(t *testing.T) {
	f := newMoveFixture(t)
	reducer := setupReservationClient(t, "r-reducer@example.com")
	waiter := setupReservationClient(t, "r-waiter@example.com")
	reduced := mustBook(t, reducer, "r-reducer@example.com", 2, f.eventID, f.from)
	mustBook(t, waiter, "r-waiter@example.com", 1, f.eventID, f.from)

	if reply := book(reducer, "", 1, f.eventID, f.from, reduced.Id); reply.ErrorCode != "" {
		t.Fatalf("reduce: %s", reply.Error)
	}
	slot := f.slot(t, f.from)
	if len(slot.Reservations) != 2 || len(slot.Queue) != 0 || slot.Reserved != len(slot.Reservations) {
		t.Errorf("timeslot after the reduction: %+v", slot)
	}
}
