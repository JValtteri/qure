package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

func setupHTTPReservation(t *testing.T, email string, capacity int) crypt.ID {
	t.Helper()
	event := state.EventFromJson(testjson.EventJson)
	event.DtStart = utils.Epoch(2300000000 + capacity)
	event.Timeslots[1100] = model.Timeslot{Size: capacity}
	eventID, err := state.CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	if _, err := state.NewClient("guest", email, crypt.Key("password"), false); err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return eventID
}

func reserveRequest(sessionKey crypt.Key, email string, size int, eventID crypt.ID, reservationID crypt.ID) string {
	return utils.UnloadJSON(ware.ReserveRequest{
		Id:          reservationID,
		SessionKey:  sessionKey,
		User:        email,
		Fingerprint: "0.0.0.0",
		HashPrint:   crypt.GenerateHash("0.0.0.0"),
		Size:        size,
		EventID:     eventID,
		Timeslot:    utils.Epoch(1100),
	})
}

func readReservationResponse(t *testing.T, response *httptest.ResponseRecorder) ware.ReservationResponse {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Errorf("reservation status: %d, body: %s", response.Code, response.Body.Bytes())
		return ware.ReservationResponse{}
	}
	var reply ware.ReservationResponse
	if err := json.NewDecoder(bytes.NewReader(response.Body.Bytes())).Decode(&reply); err != nil {
		t.Errorf("reservation response: %v, body: %s", err, response.Body.Bytes())
	}
	return reply
}

// Concurrent HTTP reservations on one timeslot keep capacity and queue
// correct, and every reservation keeps its own ID.
func TestConcurrentHTTPReservationsKeepCapacity(t *testing.T) {
	state.ResetEvents()
	state.ResetClients()
	t.Cleanup(func() {
		state.ResetEvents()
		state.ResetClients()
	})

	const capacity = 12
	const requests = 18
	email := "http-reserve@example.com"
	eventID := setupHTTPReservation(t, email, capacity)
	client, found := state.GetClientByEmail(email)
	if !found {
		t.Fatalf("test client not found")
	}
	sessionKey, err := state.AddSession(client, "guest", email, false, crypt.GenerateHash("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	replies := make([]ware.ReservationResponse, requests)
	// The server package has a request-body close helper, so the start gate
	// uses one token per worker instead of closing the channel.
	start := make(chan struct{}, requests+1)
	errors := make(chan string, requests+1)
	var wg sync.WaitGroup

	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			response := callHandler(makeReservation, "/api/user/reserve", reserveRequest(sessionKey, email, 1, eventID, ""))
			reply := readReservationResponse(t, response)
			replies[i] = reply
			if reply.Error != "" {
				errors <- fmt.Sprintf("reservation %d error: %s", i, reply.Error)
			}
		}(i)
	}
	// A reader at the HTTP seam must also see only complete reservations.
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 100; i++ {
			response := callHandler(userReservations, "/api/res/login", utils.UnloadJSON(ware.UserReservationsRequest{SessionKey: sessionKey}))
			if response.Code != http.StatusOK {
				errors <- fmt.Sprintf("user reservations status: %d", response.Code)
				return
			}
		}
	}()

	for i := 0; i < requests+1; i++ {
		start <- struct{}{}
	}
	wg.Wait()
	for len(errors) > 0 {
		t.Error(<-errors)
	}

	seen := make(map[crypt.ID]bool)
	confirmed, queued := 0, 0
	for _, reply := range replies {
		if seen[reply.Id] {
			t.Fatalf("duplicate reservation ID: %v", reply.Id)
		}
		seen[reply.Id] = true
		if reply.Confirmed == 1 {
			confirmed++
		} else {
			queued++
		}
	}
	if confirmed != capacity || queued != requests-capacity {
		t.Fatalf("expected %d confirmed and %d queued, got %d and %d", capacity, requests-capacity, confirmed, queued)
	}

	event, err := state.GetEventCopy(eventID, true)
	if err != nil {
		t.Fatalf("GetEventCopy: %v", err)
	}
	slot := event.Timeslots[1100]
	if len(slot.Reservations) != capacity || len(slot.Queue) != requests-capacity || slot.Reserved != capacity {
		t.Fatalf("unexpected timeslot after concurrent requests: %+v", slot)
	}
}

// Amend and cancel racing through HTTP handlers leave one final state that
// agrees with the stored reservation and the event timeslot.
func TestConcurrentHTTPAmendAndCancelOneFinalState(t *testing.T) {
	state.ResetEvents()
	state.ResetClients()
	t.Cleanup(func() {
		state.ResetEvents()
		state.ResetClients()
	})

	email := "http-amend@example.com"
	eventID := setupHTTPReservation(t, email, 4)
	client, found := state.GetClientByEmail(email)
	if !found {
		t.Fatalf("test client not found")
	}
	sessionKey, err := state.AddSession(client, "guest", email, false, crypt.GenerateHash("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	initial := readReservationResponse(t, callHandler(makeReservation, "/api/user/reserve", reserveRequest(sessionKey, email, 1, eventID, "")))
	if initial.Error != "" || initial.Id == "" {
		t.Fatalf("initial reservation: %+v", initial)
	}

	start := make(chan struct{}, 7)
	errors := make(chan string, 8)
	var wg sync.WaitGroup
	for worker := 0; worker < 6; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			<-start
			for i := 0; i < 6; i++ {
				var response *httptest.ResponseRecorder
				switch worker % 3 {
				case 0:
					response = callHandler(editReservation, "/api/user/amend", reserveRequest(sessionKey, email, 2, eventID, initial.Id))
				case 1:
					response = callHandler(editReservation, "/api/user/amend", reserveRequest(sessionKey, email, 1, eventID, initial.Id))
				default:
					response = callHandler(cancelReservation, "/api/user/cancel", reserveRequest(sessionKey, email, 0, eventID, initial.Id))
				}
				if response.Code != http.StatusOK {
					errors <- fmt.Sprintf("reservation status: %d, body: %s", response.Code, response.Body.Bytes())
					return
				}
				// Error bodies are expected (e.g. a cancel racing an amend on a
				// missing ID); the final state is checked after all workers end.
			}
		}(worker)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 100; i++ {
			response := callHandler(userReservations, "/api/res/login", utils.UnloadJSON(ware.UserReservationsRequest{SessionKey: sessionKey}))
			if response.Code != http.StatusOK {
				errors <- fmt.Sprintf("user reservations status: %d", response.Code)
				return
			}
		}
	}()

	for i := 0; i < 7; i++ {
		start <- struct{}{}
	}
	wg.Wait()
	for len(errors) > 0 {
		t.Error(<-errors)
	}

	event, err := state.GetEventCopy(eventID, true)
	if err != nil {
		t.Fatalf("GetEventCopy: %v", err)
	}
	slot := event.Timeslots[1100]
	view, found := state.GetReservationViewCopy(initial.Id)
	if !found {
		if countHTTPID(slot.Reservations, initial.Id) != 0 || countHTTPID(slot.Queue, initial.Id) != 0 {
			t.Fatalf("canceled reservation still in timeslot: %+v", slot)
		}
		return
	}
	if view.Size < 1 || view.Confirmed > view.Size {
		t.Fatalf("invalid final reservation: %+v", view)
	}
	if countHTTPID(slot.Reservations, view.Id) != view.Confirmed || countHTTPID(slot.Queue, view.Id) != view.Size-view.Confirmed {
		t.Fatalf("final reservation and timeslot disagree: %+v, slot=%+v", view, slot)
	}
}

func countHTTPID(ids []crypt.ID, id crypt.ID) int {
	count := 0
	for _, candidate := range ids {
		if candidate == id {
			count++
		}
	}
	return count
}
