package server

import (
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/saveload"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

// A save taken while HTTP reservations are running reloads as one consistent
// set: every stored reservation has its client, and its confirmation matches
// the event timeslot in the same file.
func TestSaveDuringHTTPTrafficReloadsConsistentSet(t *testing.T) {
	state.ResetEvents()
	state.ResetClients()
	state.ResetReservations()
	t.Cleanup(func() {
		state.ResetEvents()
		state.ResetClients()
		state.ResetReservations()
	})

	const capacity = 12
	const requests = 24
	email := "save-traffic@example.com"
	eventID := setupHTTPReservation(t, email, capacity)
	client, found := state.GetClientByEmail(email)
	if !found {
		t.Fatalf("test client not found")
	}
	sessionKey, err := state.AddSession(client.Id, "guest", email, false, crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	filename := filepath.Join(t.TempDir(), "db.gob")
	start := make(chan struct{}, requests+capacity)
	errors := make(chan string, requests+capacity+1)
	var wg sync.WaitGroup
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			body := reserveRequest(sessionKey, email, 1, eventID, "")
			response := callHandler(makeReservation, "/api/user/reserve", body)
			if response.Code != http.StatusOK {
				errors <- "reserve status: " + strconv.Itoa(response.Code)
			}
		}()
	}
	for i := 0; i < capacity; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			state.Save(filename)
		}()
	}
	for i := 0; i < requests+capacity; i++ {
		start <- struct{}{}
	}
	wg.Wait()
	for len(errors) > 0 {
		t.Error(<-errors)
	}

	// The final save is the snapshot checked below; the saves above exercise
	// the same path while the HTTP handlers are still mutating state.
	state.Save(filename)
	store, err := saveload.LoadGob(filename)
	if err != nil {
		t.Fatalf("LoadGob: %v", err)
	}
	if len(store.Reservations) != requests {
		t.Fatalf("expected %d reservations in GOB, got %d", requests, len(store.Reservations))
	}
	storedClient, found := store.Clients[client.Id]
	if !found {
		t.Fatalf("GOB is missing the client: %+v", store.Clients)
	}
	storedEvent, found := store.Events[eventID]
	if !found {
		t.Fatalf("GOB is missing the event: %+v", store.Events)
	}
	slot := storedEvent.Timeslots[utils.Epoch(1100)]
	if len(slot.Reservations) != capacity || len(slot.Queue) != requests-capacity {
		t.Fatalf("GOB timeslot is incomplete: %+v", slot)
	}

	confirmed := make(map[crypt.ID]int, len(slot.Reservations))
	queued := make(map[crypt.ID]int, len(slot.Queue))
	for _, id := range slot.Reservations {
		confirmed[id]++
	}
	for _, id := range slot.Queue {
		queued[id]++
	}
	for id, reservation := range store.Reservations {
		if reservation.Client != storedClient.Id {
			t.Errorf("reservation %v has the wrong client: %v", id, reservation.Client)
		}
		if !slices.ContainsFunc(storedClient.Reservations, func(stored *model.Reservation) bool {
			return stored != nil && stored.Id == id
		}) {
			t.Errorf("reservation %v is missing from its client", id)
		}
		if confirmed[id] != reservation.Confirmed || queued[id] != reservation.Size-reservation.Confirmed {
			t.Errorf("reservation %v disagrees with timeslot: confirmed=%d queued=%d, reservation=%+v",
				id, confirmed[id], queued[id], reservation)
		}
		if reservation.Event == nil {
			t.Errorf("reservation %v has no event", id)
			continue
		}
		embedded := reservation.Event.Timeslots[utils.Epoch(1100)]
		if !slices.Equal(embedded.Reservations, slot.Reservations) || !slices.Equal(embedded.Queue, slot.Queue) {
			t.Errorf("reservation %v embeds a different timeslot snapshot than the event", id)
		}
	}
}
