package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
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

// Event replies are encoded after the state call returns. Encoding must not
// observe timeslots that a reservation request is changing.
func TestConcurrentEventListWithReservationAmends(t *testing.T) {
	state.ResetEvents()
	state.ResetClients()
	t.Cleanup(func() {
		state.ResetEvents()
		state.ResetClients()
	})

	event := state.EventFromJson(testjson.EventJson)
	event.Timeslots[1100] = model.Timeslot{Size: 8}
	eventID, err := state.CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	email := "event-concurrency@example.com"
	client, err := state.NewClient("guest", email, crypt.Key("password"), false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	sessionKey, err := state.AddSession(client.Id, "guest", email, false, crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	var reservationIDs []crypt.ID
	for i := 0; i < 4; i++ {
		body := utils.UnloadJSON(ware.ReserveRequest{
			SessionKey:  sessionKey,
			User:        email,
			Fingerprint: "0.0.0.0",
			Size:        1,
			EventID:     eventID,
			Timeslot:    utils.Epoch(1100),
		})
		response := callHandler(makeReservation, "/api/user/reserve", body)
		if response.Code != http.StatusOK {
			t.Fatalf("reserve status: %d, body: %s", response.Code, response.Body.String())
		}
		var reserved ware.ReservationResponse
		if err := json.Unmarshal(response.Body.Bytes(), &reserved); err != nil {
			t.Fatalf("reserve response: %v", err)
		}
		if reserved.Error != "" {
			t.Fatalf("reserve error: %s", reserved.Error)
		}
		reservationIDs = append(reservationIDs, reserved.Id)
	}

	const readers = 4
	const iterations = 200
	// A buffered channel with one token per worker is the start gate. The
	// package's close helper is for request bodies, so builtin close is avoided.
	start := make(chan struct{}, readers+1)
	errors := make(chan error, readers+1)
	var wg sync.WaitGroup

	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < iterations; i++ {
				response := callHandler(getEvents, "/api/events", "{}")
				if response.Code != http.StatusOK {
					errors <- fmt.Errorf("event list status: %d", response.Code)
					return
				}
				var listed []model.Event
				if err := json.Unmarshal(response.Body.Bytes(), &listed); err != nil {
					errors <- fmt.Errorf("event list JSON: %v", err)
					return
				}
				for _, event := range listed {
					for _, slot := range event.Timeslots {
						if len(slot.Reservations) > slot.Size {
							errors <- fmt.Errorf("unstable timeslot in response: %+v", slot)
							return
						}
					}
				}
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for _, id := range reservationIDs {
			body := utils.UnloadJSON(ware.ReserveRequest{
				Id:          id,
				SessionKey:  sessionKey,
				User:        email,
				Fingerprint: "0.0.0.0",
				Size:        2,
				EventID:     eventID,
				Timeslot:    utils.Epoch(1100),
			})
			response := callHandler(editReservation, "/api/user/amend", body)
			if response.Code != http.StatusOK {
				errors <- fmt.Errorf("amend status: %d", response.Code)
				return
			}
			var amended ware.ReservationResponse
			if err := json.Unmarshal(response.Body.Bytes(), &amended); err != nil {
				errors <- fmt.Errorf("amend JSON: %v", err)
				return
			}
			if amended.Error != "" {
				errors <- fmt.Errorf("amend error: %s", amended.Error)
				return
			}
		}
	}()

	for i := 0; i < readers+1; i++ {
		start <- struct{}{}
	}
	wg.Wait()
	for len(errors) > 0 {
		t.Error(<-errors)
	}
}

func TestConcurrentEventAdminRequests(t *testing.T) {
	previousLog := log.Writer()
	log.SetOutput(io.Discard) // deleted events are an expected outcome here
	t.Cleanup(func() { log.SetOutput(previousLog) })

	state.ResetEvents()
	state.ResetClients()
	t.Cleanup(func() {
		state.ResetEvents()
		state.ResetClients()
	})

	email := "event-admin@example.com"
	admin, err := state.NewClient("admin", email, crypt.Key("password"), false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	sessionKey, err := state.AddSession(admin.Id, "admin", email, false, crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	var eventIDs []crypt.ID
	for i := 0; i < 3; i++ {
		event := state.EventFromJson(testjson.EventJson)
		event.DtStart = utils.Epoch(1800000000 + i*3600)
		id, err := state.CreateEvent(event)
		if err != nil {
			t.Fatalf("CreateEvent: %v", err)
		}
		eventIDs = append(eventIDs, id)
	}

	const workers = 4
	const iterations = 50
	start := make(chan struct{}, workers)
	errors := make(chan error, workers)
	var wg sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			<-start
			for i := 0; i < iterations; i++ {
				switch worker {
				case 0:
					event := state.EventFromJson(testjson.EventJson)
					event.DtStart = utils.Epoch(1900000000 + i*60)
					body := utils.UnloadJSON(ware.EventManipulationRequest{
						SessionKey: sessionKey, Fingerprint: "0.0.0.0", Event: event,
					})
					response := callHandler(createEvent, "/api/admin/create", body)
					if response.Code != http.StatusOK {
						errors <- fmt.Errorf("create event status: %d", response.Code)
						return
					}
				case 1:
					id := eventIDs[i%len(eventIDs)]
					event, err := state.GetEvent(id, true)
					if err != nil {
						continue // removed by another worker
					}
					event.Name = fmt.Sprintf("edited-%d", i)
					body := utils.UnloadJSON(ware.EventManipulationRequest{
						SessionKey: sessionKey, Fingerprint: "0.0.0.0", Event: event,
					})
					response := callHandler(editEvent, "/api/admin/edit", body)
					if response.Code != http.StatusOK {
						errors <- fmt.Errorf("edit event status: %d", response.Code)
						return
					}
				case 2:
					body := utils.UnloadJSON(ware.EventManipulationRequest{
						SessionKey:  sessionKey,
						Fingerprint: "0.0.0.0",
						Event:       model.Event{ID: eventIDs[i%len(eventIDs)]},
					})
					response := callHandler(deleteEvent, "/api/admin/remove", body)
					if response.Code != http.StatusOK {
						errors <- fmt.Errorf("delete event status: %d", response.Code)
						return
					}
				default:
					response := callHandler(getEvents, "/api/events", "{}")
					if response.Code != http.StatusOK {
						errors <- fmt.Errorf("event list status: %d", response.Code)
						return
					}
					body := utils.UnloadJSON(ware.EventRequest{EventID: eventIDs[i%len(eventIDs)]})
					response = callHandler(getEvent, "/api/event", body)
					if response.Code != http.StatusOK {
						errors <- fmt.Errorf("event read status: %d", response.Code)
						return
					}
				}
			}
		}(worker)
	}

	for i := 0; i < workers; i++ {
		start <- struct{}{}
	}
	wg.Wait()
	for len(errors) > 0 {
		t.Error(<-errors)
	}
}

func callHandler(handler func(http.ResponseWriter, *http.Request), path string, body string) *httptest.ResponseRecorder {
	request, err := http.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	if err != nil {
		panic(err)
	}
	response := httptest.NewRecorder()
	handler(response, request)
	return response
}
