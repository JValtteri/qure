package state

import (
	"strings"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

const (
	draftFingerprint = "0.0.0.0"
	draftSlot        = utils.Epoch(1100)
)

func setupDraftReservations(t *testing.T) (published, draft crypt.ID) {
	t.Helper()
	ResetEvents()
	ResetClients()
	t.Cleanup(func() {
		ResetEvents()
		ResetClients()
	})
	return newDraftTestEvent(t, 2300000001, false), newDraftTestEvent(t, 2300000002, true)
}

func newDraftTestEvent(t *testing.T, dtStart utils.Epoch, isDraft bool) crypt.ID {
	t.Helper()
	event := EventFromJson(testjson.EventJson)
	event.DtStart = dtStart
	event.Draft = isDraft
	event.Timeslots = map[utils.Epoch]model.Timeslot{draftSlot: {Size: 5}}
	id, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	return id
}

// newDraftTestUser returns a logged-in session for a registered client with the given role.
func newDraftTestUser(t *testing.T, role string, email string) crypt.Key {
	t.Helper()
	_, key, err := NewClientWithSession(role, email, crypt.Key("password"), crypt.HashFingerprint(draftFingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	return key
}

func draftReserve(key crypt.Key, email string, eventID crypt.ID) model.ReservationView {
	return MakeReservation(key, email, draftFingerprint, crypt.HashFingerprint(draftFingerprint), 1, eventID, draftSlot, "")
}

func TestAnonymousCannotReserveDraftEvent(t *testing.T) {
	_, draft := setupDraftReservations(t)
	email := "anon@example.com"
	sessionsBefore := len(clients.BySession)

	res := draftReserve("", email, draft)

	if res.ErrorCode != errcode.EventNotFound {
		t.Fatalf("expected %q, got %q (%q)", errcode.EventNotFound, res.ErrorCode, res.Error)
	}
	if res.Id != "" || res.Session != "" {
		t.Errorf("rejected reservation returned id %q / session %q", res.Id, res.Session)
	}
	if ClientEmailExists(email) {
		t.Errorf("rejected reservation left a temporary client for %q", email)
	}
	if len(clients.BySession) != sessionsBefore {
		t.Errorf("rejected reservation left a session")
	}
}

// draftRoleSession returns the session a caller of the given role books with.
// "anonymous" has no session; "temporary" is the account an earlier anonymous
// booking on the given published event created.
func draftRoleSession(t *testing.T, role string, email string, published crypt.ID) crypt.Key {
	t.Helper()
	switch role {
	case "anonymous":
		return ""
	case "temporary":
		first := draftReserve("", email, published)
		if first.Error != "" || first.Session == "" {
			t.Fatalf("anonymous booking: %q (%q)", first.Error, first.ErrorCode)
		}
		return first.Session
	default:
		return newDraftTestUser(t, role, email)
	}
}

func TestDraftEventReservationByRole(t *testing.T) {
	cases := []struct {
		role       string
		draftAllow bool
	}{
		{"anonymous", false},
		{"temporary", false},
		{"guest", false},
		{"staff", true},
		{"admin", true},
	}
	for _, tc := range cases {
		email := tc.role + "@example.com"
		t.Run(tc.role+"/published", func(t *testing.T) {
			published, _ := setupDraftReservations(t)
			key := draftRoleSession(t, tc.role, email, published)
			if tc.role == "temporary" {
				// The temporary account already holds a booking on the
				// first published event; book another published event.
				published = newDraftTestEvent(t, 2300000003, false)
			}
			res := draftReserve(key, email, published)
			if res.Error != "" || res.Id == "" {
				t.Fatalf("published reservation failed: %q (%q)", res.Error, res.ErrorCode)
			}
		})
		t.Run(tc.role+"/draft", func(t *testing.T) {
			published, draft := setupDraftReservations(t)
			key := draftRoleSession(t, tc.role, email, published)
			res := draftReserve(key, email, draft)
			if tc.draftAllow {
				if res.Error != "" || res.Id == "" {
					t.Fatalf("draft reservation failed: %q (%q)", res.Error, res.ErrorCode)
				}
				if view, found := GetReservationView(res.Id); !found || view.EventID != draft {
					t.Errorf("draft reservation not stored on the draft event: %+v", view)
				}
				return
			}
			missing := draftReserve(key, email, "no-such-event")
			if res.ErrorCode != errcode.EventNotFound || res.ErrorCode != missing.ErrorCode {
				t.Errorf("error code %q, missing event gives %q", res.ErrorCode, missing.ErrorCode)
			}
			if want := strings.ReplaceAll(missing.Error, "no-such-event", string(draft)); res.Error != want {
				t.Errorf("error %q, missing event gives %q", res.Error, want)
			}
			if res.Id != "" {
				t.Errorf("rejected reservation returned id %q", res.Id)
			}
		})
	}
}

// Only new reservations are blocked: the owner of a booking on an event that
// was later turned back into a draft can still amend and cancel it.
func TestOwnerCanAmendAndCancelOnEventTurnedDraft(t *testing.T) {
	published, _ := setupDraftReservations(t)
	email := "owner@example.com"
	key := newDraftTestUser(t, "guest", email)
	booked := draftReserve(key, email, published)
	if booked.Error != "" {
		t.Fatalf("booking: %q", booked.Error)
	}

	event, err := GetEvent(published, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	event.Draft = true
	if _, err := EditEvent(event); err != nil {
		t.Fatalf("EditEvent: %v", err)
	}

	hash := crypt.HashFingerprint(draftFingerprint)
	amended := MakeReservation(key, email, draftFingerprint, hash, 3, published, draftSlot, booked.Id)
	if amended.Error != "" || amended.Size != 3 {
		t.Fatalf("amend on draft event: size %d, %q (%q)", amended.Size, amended.Error, amended.ErrorCode)
	}
	cancelled := CancelReservation(key, email, draftFingerprint, hash, 0, published, draftSlot, booked.Id)
	if cancelled.Error != "" {
		t.Fatalf("cancel on draft event: %q (%q)", cancelled.Error, cancelled.ErrorCode)
	}
	if _, found := GetReservationView(booked.Id); found {
		t.Errorf("cancelled reservation still stored")
	}
}
