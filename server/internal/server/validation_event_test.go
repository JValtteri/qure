package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

func eventValidationBody(event model.Event) string {
	return utils.UnloadJSON(ware.EventManipulationRequest{Event: event})
}

func eventValidationTimeslots(count int, size int) map[utils.Epoch]model.Timeslot {
	slots := make(map[utils.Epoch]model.Timeslot, count)
	for i := 0; i < count; i++ {
		slots[utils.Epoch(1000+i)] = model.Timeslot{Size: size}
	}
	return slots
}

func TestEventManipulationValidationRejectsInvalidCreate(t *testing.T) {
	tests := []struct {
		name  string
		event model.Event
		want  string
	}{
		{
			name:  "blank name",
			event: model.Event{Name: "   "},
			want:  `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"Name":"required"}}`,
		},
		{
			name:  "overlong name",
			event: model.Event{Name: strings.Repeat("a", 36)},
			want:  `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"Name":"too long"}}`,
		},
		{
			name:  "overlong short description",
			event: model.Event{Name: "Event", ShortDescription: strings.Repeat("a", 41)},
			want:  `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"ShortDescription":"too long"}}`,
		},
		{
			name:  "overlong long description",
			event: model.Event{Name: "Event", LongDescription: strings.Repeat("a", 5001)},
			want:  `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"LongDescription":"too long"}}`,
		},
		{
			name:  "too many timeslots",
			event: model.Event{Name: "Event", Timeslots: eventValidationTimeslots(101, 1)},
			want:  `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"Timeslots":"too many"}}`,
		},
		{
			name:  "timeslot size negative",
			event: model.Event{Name: "Event", Timeslots: eventValidationTimeslots(1, -1)},
			want:  `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"Timeslots":"out of range"}}`,
		},
		{
			name:  "timeslot size over cap",
			event: model.Event{Name: "Event", Timeslots: eventValidationTimeslots(1, 1001)},
			want:  `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"Timeslots":"out of range"}}`,
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			response := postBody(createEvent, "/api/admin/create", eventValidationBody(testCase.event), "203.0.113.9:4567")
			assertInvalidRequest(t, response, testCase.want)
		})
	}
}

func TestEventManipulationValidationRejectsInvalidEditAndRemove(t *testing.T) {
	tests := []struct {
		name    string
		handler func(http.ResponseWriter, *http.Request)
		path    string
		event   model.Event
		want    string
	}{
		{
			name:    "edit missing id",
			handler: editEvent,
			path:    "/api/admin/edit",
			event:   model.Event{Name: "Event"},
			want:    `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"ID":"required"}}`,
		},
		{
			name:    "edit overlong id",
			handler: editEvent,
			path:    "/api/admin/edit",
			event:   model.Event{ID: crypt.ID(strings.Repeat("a", 65)), Name: "Event"},
			want:    `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"ID":"too long"}}`,
		},
		{
			name:    "edit blank name",
			handler: editEvent,
			path:    "/api/admin/edit",
			event:   model.Event{ID: "existing-event", Name: "   "},
			want:    `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"Name":"required"}}`,
		},
		{
			name:    "remove missing id",
			handler: deleteEvent,
			path:    "/api/admin/remove",
			event:   model.Event{},
			want:    `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"ID":"required"}}`,
		},
		{
			name:    "remove overlong id",
			handler: deleteEvent,
			path:    "/api/admin/remove",
			event:   model.Event{ID: crypt.ID(strings.Repeat("a", 65))},
			want:    `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"ID":"too long"}}`,
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			response := postBody(testCase.handler, testCase.path, eventValidationBody(testCase.event), "203.0.113.9:4567")
			assertInvalidRequest(t, response, testCase.want)
		})
	}
}

func TestEventRequestValidationRequiresEventID(t *testing.T) {
	tests := []struct {
		name    string
		handler func(http.ResponseWriter, *http.Request)
		path    string
	}{
		{"single event", getEvent, "/api/event"},
		{"event reservations", getEventReservations, "/api/admin/reservations"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			response := postBody(testCase.handler, testCase.path, `{}`, "203.0.113.9:4567")
			assertInvalidRequest(t, response, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"EventID":"required"}}`)
		})
	}
}

func TestEventRequestValidationRejectsOverlongEventID(t *testing.T) {
	body := `{"EventID":"` + strings.Repeat("a", 65) + `"}`
	response := postBody(getEvent, "/api/event", body, "203.0.113.9:4567")
	assertInvalidRequest(t, response, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"EventID":"too long"}}`)
}

func TestEventListValidationAllowsEmptyBody(t *testing.T) {
	response := postBody(getEvents, "/api/events", "", "203.0.113.9:4567")
	if response.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusOK, response.Code, response.Body.String())
	}
}

// A timeslot with 0 seats is closed but valid, and an event whose timeslots
// are all closed can still be saved.
func TestEventValidationAcceptsZeroSeatTimeslots(t *testing.T) {
	event := model.Event{Name: "Event", Timeslots: eventValidationTimeslots(2, 0)}
	request := ware.EventManipulationRequest{Event: event}
	for _, path := range []string{"/api/admin/create", "/api/admin/edit"} {
		request.Event.ID = "event-id"
		if fields := request.Validate(path); len(fields) != 0 {
			t.Errorf("%s: expected zero-seat timeslots to be valid, got %v", path, fields)
		}
	}
}

func TestEventValidationValidFlowsStillSucceed(t *testing.T) {
	state.ResetEvents()
	state.ResetClients()
	t.Cleanup(func() {
		state.ResetEvents()
		state.ResetClients()
	})

	email := "event-validation@example.com"
	admin, err := state.NewClient("admin", email, crypt.Key("password"), false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	sessionKey, err := state.AddSession(admin.Id, "admin", email, false, crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	event := state.EventFromJson(testjson.EventJson)
	event.Name = "  Test event  "
	event.ShortDescription = "  short description  "
	event.LongDescription = "  long description  "
	event.Timeslots = map[utils.Epoch]model.Timeslot{1100: {Size: 10}}
	createBody := utils.UnloadJSON(ware.EventManipulationRequest{
		SessionKey:  sessionKey,
		Fingerprint: "0.0.0.0",
		Event:       event,
	})
	response := callHandler(createEvent, "/api/admin/create", createBody)
	if response.Code != http.StatusOK {
		t.Fatalf("create status: %d, body: %s", response.Code, response.Body.String())
	}
	var created ware.EventManipulationResponse
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatalf("create response: %v", err)
	}
	if created.Error != "" {
		t.Fatalf("create error: %s", created.Error)
	}
	if created.EventID == "" {
		t.Fatal("create did not return an event ID")
	}

	stored, err := state.GetEvent(created.EventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	if stored.Name != "Test event" {
		t.Errorf("Expected trimmed name %q, got %q", "Test event", stored.Name)
	}
	if stored.ShortDescription != "short description" {
		t.Errorf("Expected trimmed short description %q, got %q", "short description", stored.ShortDescription)
	}
	if stored.LongDescription != "long description" {
		t.Errorf("Expected trimmed long description %q, got %q", "long description", stored.LongDescription)
	}

	readBody := utils.UnloadJSON(ware.EventRequest{EventID: crypt.ID("  " + string(created.EventID) + "  ")})
	response = callHandler(getEvent, "/api/event", readBody)
	if response.Code != http.StatusOK {
		t.Fatalf("read status: %d, body: %s", response.Code, response.Body.String())
	}
	var read model.Event
	if err := json.Unmarshal(response.Body.Bytes(), &read); err != nil {
		t.Fatalf("read response: %v", err)
	}
	if read.Name != "Test event" {
		t.Errorf("Expected padded event ID to resolve to %q, got %q", "Test event", read.Name)
	}

	event.ID = crypt.ID("  " + string(created.EventID) + "  ")
	event.Name = "Edited event"
	editBody := utils.UnloadJSON(ware.EventManipulationRequest{
		SessionKey:  sessionKey,
		Fingerprint: "0.0.0.0",
		Event:       event,
	})
	response = callHandler(editEvent, "/api/admin/edit", editBody)
	if response.Code != http.StatusOK {
		t.Fatalf("edit status: %d, body: %s", response.Code, response.Body.String())
	}
	var edited ware.EventManipulationResponse
	if err := json.Unmarshal(response.Body.Bytes(), &edited); err != nil {
		t.Fatalf("edit response: %v", err)
	}
	if edited.Error != "" {
		t.Fatalf("edit error: %s", edited.Error)
	}

	removeBody := utils.UnloadJSON(ware.EventManipulationRequest{
		SessionKey:  sessionKey,
		Fingerprint: "0.0.0.0",
		Event:       model.Event{ID: created.EventID},
	})
	response = callHandler(deleteEvent, "/api/admin/remove", removeBody)
	if response.Code != http.StatusOK {
		t.Fatalf("remove status: %d, body: %s", response.Code, response.Body.String())
	}
	var removed ware.EventManipulationResponse
	if err := json.Unmarshal(response.Body.Bytes(), &removed); err != nil {
		t.Fatalf("remove response: %v", err)
	}
	if removed.Error != "" {
		t.Fatalf("remove error: %s", removed.Error)
	}
}
