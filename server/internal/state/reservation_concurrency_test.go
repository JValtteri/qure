package state

import (
	"sync"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

func resetReservationState(t *testing.T) {
	t.Helper()
	reset := func() {
		ResetEvents()
		ResetClients()
		reservations.ByID = make(map[crypt.ID]model.Reservation)
		reservations.ByEmail = make(map[string]*model.Reservation)
	}
	reset()
	t.Cleanup(reset)
}

func setupReservationClient(t *testing.T, email string) crypt.Key {
	t.Helper()
	client, err := NewClient("guest", email, crypt.Key("password"), false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	key, err := AddSession(client, "guest", email, false, crypt.GenerateHash("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	return key
}

func setupReservationEvent(t *testing.T, size int, timeslot utils.Epoch) crypt.ID {
	t.Helper()
	event := EventFromJson(testjson.EventJson)
	event.Timeslots[timeslot] = model.Timeslot{Size: size}
	id, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	return id
}

func TestClientReservationViewsUseStoredState(t *testing.T) {
	resetReservationState(t)
	const timeslot utils.Epoch = 1100
	eventID := setupReservationEvent(t, 2, timeslot)
	firstKey := setupReservationClient(t, "list-first@example.com")
	secondKey := setupReservationClient(t, "list-second@example.com")

	first := MakeReservation(firstKey, "list-first@example.com", "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 2, eventID, timeslot, "")
	if first.Error != "" {
		t.Fatalf("first reservation: %s", first.Error)
	}
	second := MakeReservation(secondKey, "list-second@example.com", "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 1, eventID, timeslot, "")
	if second.Error != "" || second.Confirmed != 0 {
		t.Fatalf("second reservation should be queued: %+v", second)
	}
	if err := CancelReservation(firstKey, "list-first@example.com", "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 0, eventID, timeslot, first.Id); err.Error != "" {
		t.Fatalf("cancel: %s", err.Error)
	}

	views := GetReservationViewsBySession(secondKey)
	if len(views) != 1 || views[0].Id != second.Id || views[0].Confirmed != 1 || views[0].EventID != eventID {
		t.Fatalf("session reservation views did not reflect promotion: %+v", views)
	}
	clientCopy, found := GetClientByEmailCopy("list-second@example.com")
	if !found {
		t.Fatalf("client not found")
	}
	byClient := GetClientReservationViews(clientCopy.Id)
	if len(byClient) != 1 || byClient[0].Id != second.Id || byClient[0].Confirmed != 1 {
		t.Fatalf("client reservation views did not reflect promotion: %+v", byClient)
	}
}

func countID(ids []crypt.ID, id crypt.ID) int {
	count := 0
	for _, candidate := range ids {
		if candidate == id {
			count++
		}
	}
	return count
}

// A reservation reply must be the small view: callers get the event fields
// they need without a copy of the event's timeslot map.
func TestReservationReplyIsSmallView(t *testing.T) {
	resetReservationState(t)
	const timeslot utils.Epoch = 1100
	eventID := setupReservationEvent(t, 2, timeslot)
	email := "reply-view@example.com"
	key := setupReservationClient(t, email)

	reply := MakeReservation(key, email, "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 1, eventID, timeslot, "")

	var view model.ReservationView = reply
	if view.Error != "" {
		t.Fatalf("MakeReservation: %s", view.Error)
	}
	if view.EventID != eventID || view.EventName == "" || view.Id == "" {
		t.Fatalf("reply does not carry small event fields: %+v", view)
	}
	if view.Confirmed != 1 || view.Session != key {
		t.Fatalf("unexpected reservation view: %+v", view)
	}
}

// Concurrent creates on one timeslot must not lose capacity or produce
// duplicate reservation IDs. The extra requests must queue in full.
func TestConcurrentReservationsKeepCapacityQueueAndUniqueIDs(t *testing.T) {
	resetReservationState(t)
	const timeslot utils.Epoch = 1100
	const capacity = 16
	const requests = 24
	eventID := setupReservationEvent(t, capacity, timeslot)
	email := "concurrent-reserve@example.com"
	key := setupReservationClient(t, email)

	replies := make([]model.ReservationView, requests)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			replies[i] = MakeReservation(key, email, "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 1, eventID, timeslot, "")
		}(i)
	}
	close(start)
	wg.Wait()

	seen := make(map[crypt.ID]bool)
	confirmed, queued := 0, 0
	for i, reply := range replies {
		if reply.Error != "" {
			t.Fatalf("reservation %d failed: %s", i, reply.Error)
		}
		if seen[reply.Id] {
			t.Fatalf("duplicate reservation ID: %v", reply.Id)
		}
		seen[reply.Id] = true
		switch reply.Confirmed {
		case 1:
			confirmed++
		case 0:
			queued++
		default:
			t.Fatalf("unexpected confirmed count: %+v", reply)
		}
	}
	if confirmed != capacity || queued != requests-capacity {
		t.Fatalf("expected %d confirmed and %d queued, got %d and %d", capacity, requests-capacity, confirmed, queued)
	}

	event, err := GetEventCopy(eventID, true)
	if err != nil {
		t.Fatalf("GetEventCopy: %v", err)
	}
	slot := event.Timeslots[timeslot]
	if len(slot.Reservations) != capacity || len(slot.Queue) != requests-capacity || slot.Reserved != capacity {
		t.Fatalf("unexpected timeslot: %+v", slot)
	}
	for _, reply := range replies {
		stored, found := GetReservationViewCopy(reply.Id)
		if !found || stored.Confirmed != reply.Confirmed {
			t.Fatalf("stored reservation disagrees with reply: %+v, found=%v", stored, found)
		}
		inReservations := countID(slot.Reservations, reply.Id)
		inQueue := countID(slot.Queue, reply.Id)
		if inReservations != reply.Confirmed || inQueue != reply.Size-reply.Confirmed {
			t.Fatalf("reservation %v has %d confirmed and %d queued slots in timeslot, view says %+v", reply.Id, inReservations, inQueue, reply)
		}
	}
}

// Create, amend and cancel racing on one reservation must leave one
// self-consistent final state: the stored reservation and timeslot agree.
func TestConcurrentAmendAndCancelHaveOneFinalState(t *testing.T) {
	resetReservationState(t)
	const timeslot utils.Epoch = 1100
	eventID := setupReservationEvent(t, 4, timeslot)
	email := "concurrent-amend@example.com"
	key := setupReservationClient(t, email)
	initial := MakeReservation(key, email, "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 1, eventID, timeslot, "")
	if initial.Error != "" {
		t.Fatalf("initial reservation: %s", initial.Error)
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	for worker := 0; worker < 6; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			<-start
			for i := 0; i < 6; i++ {
				switch worker % 3 {
				case 0:
					MakeReservation(key, email, "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 2, eventID, timeslot, initial.Id)
				case 1:
					MakeReservation(key, email, "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 1, eventID, timeslot, initial.Id)
				default:
					CancelReservation(key, email, "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 0, eventID, timeslot, initial.Id)
				}
			}
		}(worker)
	}
	close(start)
	wg.Wait()

	event, err := GetEventCopy(eventID, true)
	if err != nil {
		t.Fatalf("GetEventCopy: %v", err)
	}
	slot := event.Timeslots[timeslot]
	view, found := GetReservationViewCopy(initial.Id)
	if !found {
		if countID(slot.Reservations, initial.Id) != 0 || countID(slot.Queue, initial.Id) != 0 {
			t.Fatalf("canceled reservation is still in the timeslot: %+v", slot)
		}
		return
	}
	if view.Confirmed > view.Size || view.Size < 1 {
		t.Fatalf("invalid final reservation: %+v", view)
	}
	if countID(slot.Reservations, view.Id) != view.Confirmed || countID(slot.Queue, view.Id) != view.Size-view.Confirmed {
		t.Fatalf("final reservation and timeslot disagree: %+v, slot=%+v", view, slot)
	}
}

// Promotion must update each promoted reservation's confirmed count once,
// including the copy exposed on the owning client.
func TestQueuePromotionUpdatesConfirmedCountsOnce(t *testing.T) {
	resetReservationState(t)
	const timeslot utils.Epoch = 1100
	const capacity = 2
	eventID := setupReservationEvent(t, capacity, timeslot)
	clients := []crypt.Key{
		setupReservationClient(t, "promote-a@example.com"),
		setupReservationClient(t, "promote-b@example.com"),
		setupReservationClient(t, "promote-c@example.com"),
		setupReservationClient(t, "promote-d@example.com"),
	}
	emails := []string{"promote-a@example.com", "promote-b@example.com", "promote-c@example.com", "promote-d@example.com"}

	first := MakeReservation(clients[0], emails[0], "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 2, eventID, timeslot, "")
	if first.Error != "" {
		t.Fatalf("first reservation: %s", first.Error)
	}
	var waiting []model.ReservationView
	for i := 1; i < len(clients); i++ {
		res := MakeReservation(clients[i], emails[i], "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 1, eventID, timeslot, "")
		if res.Error != "" {
			t.Fatalf("queued reservation %d: %s", i, res.Error)
		}
		if res.Confirmed != 0 {
			t.Fatalf("reservation %d should be queued, got %+v", i, res)
		}
		waiting = append(waiting, res)
	}

	canceled := CancelReservation(clients[0], emails[0], "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 0, eventID, timeslot, first.Id)
	if canceled.Error != "" {
		t.Fatalf("cancel: %s", canceled.Error)
	}

	event, err := GetEventCopy(eventID, true)
	if err != nil {
		t.Fatalf("GetEventCopy: %v", err)
	}
	slot := event.Timeslots[timeslot]
	if len(slot.Reservations) != capacity || len(slot.Queue) != 1 || slot.Reserved != capacity {
		t.Fatalf("promotion left wrong timeslot: %+v", slot)
	}
	for i, view := range waiting {
		wantConfirmed := 1
		if i == len(waiting)-1 {
			wantConfirmed = 0 // only two of the three queued slots fit
		}
		stored, found := GetReservationViewCopy(view.Id)
		if !found || stored.Confirmed != wantConfirmed {
			t.Fatalf("promoted reservation %d has confirmed=%d, want %d: %+v, found=%v", i, stored.Confirmed, wantConfirmed, stored, found)
		}
		if countID(slot.Reservations, view.Id) != wantConfirmed || countID(slot.Queue, view.Id) != 1-wantConfirmed {
			t.Fatalf("promotion %d disagrees with timeslot: %+v", i, slot)
		}
		clientCopy, found := GetClientByIDCopy(view.Client)
		if !found {
			t.Fatalf("client for promoted reservation %d not found", i)
		}
		if len(clientCopy.Reservations) != 1 || clientCopy.Reservations[0].Confirmed != wantConfirmed {
			t.Fatalf("client copy did not see promotion: %+v", clientCopy.Reservations)
		}
	}
}
