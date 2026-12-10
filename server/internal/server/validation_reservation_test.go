package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

func assertReservationValidationError(t *testing.T, response *httptest.ResponseRecorder, want map[string]string) {
	t.Helper()
	if response.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusBadRequest, response.Code, response.Body.String())
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %q", got)
	}
	var body invalidRequestResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("Invalid error body %q: %v", response.Body.String(), err)
	}
	if body.Error != "invalid request" {
		t.Errorf("Expected error %q, got %q", "invalid request", body.Error)
	}
	if len(body.Fields) != len(want) {
		t.Fatalf("Expected fields %v, got %v", want, body.Fields)
	}
	for field, reason := range want {
		if body.Fields[field] != reason {
			t.Errorf("Expected field %q reason %q, got %q (all fields: %v)", field, reason, body.Fields[field], body.Fields)
		}
	}
}

func reservationValidationBody(rq ware.ReserveRequest) string {
	return utils.UnloadJSON(rq)
}

// postReservationValidation keeps the request body's session fields intact by
// leaving RemoteAddr empty, matching the handler unit-test seam.
func postReservationValidation(t *testing.T, handler func(http.ResponseWriter, *http.Request), path string, body string) *httptest.ResponseRecorder {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	response := httptest.NewRecorder()
	handler(response, request)
	return response
}

func setupReservationValidation(t *testing.T, email string, capacity int) (crypt.ID, crypt.Key) {
	t.Helper()
	state.ResetEvents()
	state.ResetClients()
	t.Cleanup(func() {
		state.ResetEvents()
		state.ResetClients()
	})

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
	client, found := state.GetClientByEmail(email)
	if !found {
		t.Fatalf("test client not found")
	}
	sessionKey, err := state.AddSession(client.Id, "guest", email, false, crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	return eventID, sessionKey
}

func readReservationValidationResponse(t *testing.T, response *httptest.ResponseRecorder) ware.ReservationResponse {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusOK, response.Code, response.Body.String())
	}
	var reply ware.ReservationResponse
	if err := json.Unmarshal(response.Body.Bytes(), &reply); err != nil {
		t.Fatalf("Invalid reservation response %q: %v", response.Body.String(), err)
	}
	return reply
}

type reservationValidationCase struct {
	name    string
	handler func(http.ResponseWriter, *http.Request)
	path    string
	body    string
	want    map[string]string
}

func runReservationValidationCases(t *testing.T, cases []reservationValidationCase) {
	t.Helper()
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := postReservationValidation(t, testCase.handler, testCase.path, testCase.body)
			assertReservationValidationError(t, response, testCase.want)
		})
	}
}

func TestReservationValidationRequiresFields(t *testing.T) {
	runReservationValidationCases(t, []reservationValidationCase{
		{
			name:    "reserve missing event id",
			handler: makeReservation,
			path:    "/api/user/reserve",
			body:    reservationValidationBody(ware.ReserveRequest{User: "alice@example.com", Size: 1}),
			want:    map[string]string{"EventID": "required"},
		},
		{
			name:    "reserve missing user",
			handler: makeReservation,
			path:    "/api/user/reserve",
			body:    reservationValidationBody(ware.ReserveRequest{EventID: "event-123", Size: 1}),
			want:    map[string]string{"User": "required"},
		},
		{
			name:    "reserve zero size",
			handler: makeReservation,
			path:    "/api/user/reserve",
			body:    reservationValidationBody(ware.ReserveRequest{EventID: "event-123", User: "alice@example.com", Size: 0}),
			want:    map[string]string{"Size": "out of range"},
		},
		{
			name:    "amend missing event id",
			handler: editReservation,
			path:    "/api/user/amend",
			body:    reservationValidationBody(ware.ReserveRequest{Id: "reservation-123", User: "alice@example.com", Size: 1}),
			want:    map[string]string{"EventID": "required"},
		},
		{
			name:    "amend missing id",
			handler: editReservation,
			path:    "/api/user/amend",
			body:    reservationValidationBody(ware.ReserveRequest{EventID: "event-123", User: "alice@example.com", Size: 2}),
			want:    map[string]string{"Id": "required"},
		},
		{
			name:    "cancel missing id",
			handler: cancelReservation,
			path:    "/api/user/cancel",
			body:    reservationValidationBody(ware.ReserveRequest{EventID: "event-123", User: "alice@example.com", Size: 0}),
			want:    map[string]string{"Id": "required"},
		},
	})
}

func TestReservationValidationRejectsOverlongFields(t *testing.T) {
	tooLongID := strings.Repeat("e", 65)
	tooLongUser := strings.Repeat("u", 255) + "@example.com"
	runReservationValidationCases(t, []reservationValidationCase{
		{
			name:    "reserve overlong event id",
			handler: makeReservation,
			path:    "/api/user/reserve",
			body:    reservationValidationBody(ware.ReserveRequest{EventID: crypt.ID(tooLongID), User: "alice@example.com", Size: 1}),
			want:    map[string]string{"EventID": "too long"},
		},
		{
			name:    "reserve overlong user",
			handler: makeReservation,
			path:    "/api/user/reserve",
			body:    reservationValidationBody(ware.ReserveRequest{EventID: "event-123", User: tooLongUser, Size: 1}),
			want:    map[string]string{"User": "too long"},
		},
		{
			name:    "reserve size above cap",
			handler: makeReservation,
			path:    "/api/user/reserve",
			body:    reservationValidationBody(ware.ReserveRequest{EventID: "event-123", User: "alice@example.com", Size: 101}),
			want:    map[string]string{"Size": "out of range"},
		},
		{
			name:    "reserve overlong id",
			handler: makeReservation,
			path:    "/api/user/reserve",
			body:    reservationValidationBody(ware.ReserveRequest{Id: crypt.ID(tooLongID), EventID: "event-123", User: "alice@example.com", Size: 1}),
			want:    map[string]string{"Id": "too long"},
		},
		{
			name:    "amend overlong id",
			handler: editReservation,
			path:    "/api/user/amend",
			body:    reservationValidationBody(ware.ReserveRequest{Id: crypt.ID(tooLongID), EventID: "event-123", User: "alice@example.com", Size: 1}),
			want:    map[string]string{"Id": "too long"},
		},
		{
			name:    "amend overlong user",
			handler: editReservation,
			path:    "/api/user/amend",
			body:    reservationValidationBody(ware.ReserveRequest{Id: "reservation-123", EventID: "event-123", User: tooLongUser, Size: 1}),
			want:    map[string]string{"User": "too long"},
		},
		{
			name:    "amend size above cap",
			handler: editReservation,
			path:    "/api/user/amend",
			body:    reservationValidationBody(ware.ReserveRequest{Id: "reservation-123", EventID: "event-123", User: "alice@example.com", Size: 101}),
			want:    map[string]string{"Size": "out of range"},
		},
		{
			name:    "cancel overlong id",
			handler: cancelReservation,
			path:    "/api/user/cancel",
			body:    reservationValidationBody(ware.ReserveRequest{Id: crypt.ID(tooLongID), EventID: "event-123", User: "alice@example.com", Size: 0}),
			want:    map[string]string{"Id": "too long"},
		},
		{
			name:    "cancel overlong user",
			handler: cancelReservation,
			path:    "/api/user/cancel",
			body:    reservationValidationBody(ware.ReserveRequest{Id: "reservation-123", EventID: "event-123", User: tooLongUser, Size: 0}),
			want:    map[string]string{"User": "too long"},
		},
	})
}

func TestReservationValidationCancelRequiresZeroSize(t *testing.T) {
	runReservationValidationCases(t, []reservationValidationCase{
		{
			name:    "cancel size one",
			handler: cancelReservation,
			path:    "/api/user/cancel",
			body:    reservationValidationBody(ware.ReserveRequest{Id: "reservation-123", EventID: "event-123", User: "alice@example.com", Size: 1}),
			want:    map[string]string{"Size": "out of range"},
		},
		{
			name:    "cancel size above cap",
			handler: cancelReservation,
			path:    "/api/user/cancel",
			body:    reservationValidationBody(ware.ReserveRequest{Id: "reservation-123", EventID: "event-123", User: "alice@example.com", Size: 101}),
			want:    map[string]string{"Size": "out of range"},
		},
	})
}

func TestReservationValidationTrimsFields(t *testing.T) {
	eventID, sessionKey := setupReservationValidation(t, "trim@example.com", 4)
	body := reservationValidationBody(ware.ReserveRequest{
		SessionKey:  sessionKey,
		User:        "  trim@example.com  ",
		Fingerprint: "0.0.0.0",
		Size:        1,
		EventID:     crypt.ID("  " + string(eventID) + "  "),
		Timeslot:    utils.Epoch(1100),
	})
	response := postReservationValidation(t, makeReservation, "/api/user/reserve", body)
	reply := readReservationValidationResponse(t, response)
	if reply.Error != "" {
		t.Fatalf("Expected reservation success, got error: %s", reply.Error)
	}
	if reply.EventID != eventID {
		t.Errorf("Expected trimmed event ID %q, got %q", eventID, reply.EventID)
	}
}

func TestReservationValidationValidFlowsStillSucceed(t *testing.T) {
	email := "valid-reservation@example.com"
	eventID, sessionKey := setupReservationValidation(t, email, 10)

	reserved := readReservationValidationResponse(t, postReservationValidation(t, makeReservation, "/api/user/reserve", reservationValidationBody(ware.ReserveRequest{
		SessionKey:  sessionKey,
		User:        email,
		Fingerprint: "0.0.0.0",
		Size:        1,
		EventID:     eventID,
		Timeslot:    utils.Epoch(1100),
	})))
	if reserved.Error != "" || reserved.Id == "" {
		t.Fatalf("Expected reservation success, got: %+v", reserved)
	}

	amended := readReservationValidationResponse(t, postReservationValidation(t, editReservation, "/api/user/amend", reservationValidationBody(ware.ReserveRequest{
		Id:          reserved.Id,
		SessionKey:  sessionKey,
		User:        email,
		Fingerprint: "0.0.0.0",
		Size:        2,
		EventID:     eventID,
		Timeslot:    utils.Epoch(1100),
	})))
	if amended.Error != "" || amended.Id != reserved.Id || amended.Size != 2 {
		t.Fatalf("Expected amend success, got: %+v", amended)
	}

	canceled := readReservationValidationResponse(t, postReservationValidation(t, cancelReservation, "/api/user/cancel", reservationValidationBody(ware.ReserveRequest{
		Id:          reserved.Id,
		SessionKey:  sessionKey,
		User:        email,
		Fingerprint: "0.0.0.0",
		Size:        0,
		EventID:     eventID,
		Timeslot:    utils.Epoch(1100),
	})))
	if canceled.Error != "" || canceled.Id != reserved.Id {
		t.Fatalf("Expected cancel success, got: %+v", canceled)
	}
}

func TestReservationValidationRejectsBeforeStateMutation(t *testing.T) {
	eventID, sessionKey := setupReservationValidation(t, "nomutation@example.com", 5)
	body := reservationValidationBody(ware.ReserveRequest{
		SessionKey:  sessionKey,
		User:        "nomutation@example.com",
		Fingerprint: "0.0.0.0",
		Size:        101,
		EventID:     eventID,
		Timeslot:    utils.Epoch(1100),
	})
	response := postReservationValidation(t, makeReservation, "/api/user/reserve", body)
	assertReservationValidationError(t, response, map[string]string{"Size": "out of range"})

	event, err := state.GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	slot := event.Timeslots[1100]
	if slot.Reserved != 0 || len(slot.Reservations) != 0 || len(slot.Queue) != 0 {
		t.Fatalf("Invalid reservation mutated timeslot: %+v", slot)
	}
}
