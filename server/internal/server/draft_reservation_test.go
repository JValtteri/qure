package server

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

func httpDraftTestEvent(t *testing.T, dtStart utils.Epoch, isDraft bool) crypt.ID {
	t.Helper()
	event := state.EventFromJson(testjson.EventJson)
	event.DtStart = dtStart
	event.Draft = isDraft
	event.Timeslots = map[utils.Epoch]model.Timeslot{1100: {Size: 5}}
	id, err := state.CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	return id
}

// A draft event can be booked through /api/user/reserve only by staff and
// admins; everyone else gets the missing-event reply.
func TestReserveEndpointDraftEventByRole(t *testing.T) {
	cases := []struct {
		role       string // "" is an anonymous visitor
		draftAllow bool
	}{
		{"", false},
		{"guest", false},
		{"staff", true},
		{"admin", true},
	}
	for _, tc := range cases {
		name := tc.role
		if name == "" {
			name = "anonymous"
		}
		t.Run(name, func(t *testing.T) {
			state.ResetEvents()
			state.ResetClients()
			t.Cleanup(func() {
				state.ResetEvents()
				state.ResetClients()
			})
			published := httpDraftTestEvent(t, 2300000001, false)
			draft := httpDraftTestEvent(t, 2300000002, true)
			email := name + "@example.com"
			var key crypt.Key
			if tc.role != "" {
				_, sessionKey, err := state.NewClientWithSession(tc.role, email, crypt.Key("password"), crypt.HashFingerprint("0.0.0.0"))
				if err != nil {
					t.Fatalf("NewClientWithSession: %v", err)
				}
				key = sessionKey
			}

			draftResponse := callHandler(makeReservation, "/api/user/reserve", reserveRequest(key, email, 1, draft, ""))
			onDraft := readReservationResponse(t, draftResponse)
			if !tc.draftAllow {
				assertNoSessionCookie(t, draftResponse)
			}
			if tc.draftAllow {
				if onDraft.Error != "" || onDraft.Id == "" {
					t.Fatalf("draft reservation failed: %q (%q)", onDraft.Error, onDraft.ErrorCode)
				}
			} else {
				if onDraft.ErrorCode != errcode.EventNotFound || onDraft.Id != "" || onDraft.Session != "" {
					t.Fatalf("draft reservation: code %q, id %q, session %q", onDraft.ErrorCode, onDraft.Id, onDraft.Session)
				}
				if tc.role == "" && state.ClientEmailExists(email) {
					t.Errorf("rejected anonymous reservation left a temporary client")
				}
			}

			onPublished := readReservationResponse(t, callHandler(makeReservation, "/api/user/reserve", reserveRequest(key, email, 1, published, "")))
			if onPublished.Error != "" || onPublished.Id == "" {
				t.Fatalf("published reservation failed: %q (%q)", onPublished.Error, onPublished.ErrorCode)
			}
		})
	}
}
