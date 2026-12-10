package middleware

import (
	"log"
	"strings"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

type adminReservationFixture struct {
	adminKey      crypt.Key
	userKey       crypt.Key
	reservationID crypt.ID
	eventID       crypt.ID
}

const (
	arAdminEmail  = "res-admin@example.com"
	arUserEmail   = "res-owner@example.com"
	arFingerprint = "res-print"
)

// setupAdminReservation makes an admin, a guest and one guest reservation.
func setupAdminReservation(t *testing.T) adminReservationFixture {
	t.Helper()
	state.ResetEvents()
	state.ResetClients()
	t.Cleanup(func() {
		state.ResetEvents()
		state.ResetClients()
	})
	login := func(role, email string) crypt.Key {
		if _, err := state.NewClient(role, email, crypt.Key("password1"), false); err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		auth := Login(LoginRequest{User: email, Password: "password1", HashPrint: crypt.GenerateHash(arFingerprint)})
		if !auth.Authenticated {
			t.Fatalf("login failed for %s: %v", email, auth.Error)
		}
		return auth.SessionKey
	}
	fx := adminReservationFixture{adminKey: login("admin", arAdminEmail), userKey: login("guest", arUserEmail)}

	eventResp := MakeEvent(EventManipulationRequest{fx.adminKey, arFingerprint, state.EventFromJson(testjson.EventJson)})
	fx.eventID = eventResp.EventID
	res := MakeReservation(ReserveRequest{
		SessionKey: fx.userKey, User: arUserEmail, Fingerprint: arFingerprint,
		Size: 1, EventID: fx.eventID, Timeslot: utils.Epoch(1100),
	})
	if res.Error != "" {
		t.Fatalf("reservation failed: %v", res.Error)
	}
	fx.reservationID = res.Id
	return fx
}

func captureGdprLines(t *testing.T) func() []string {
	t.Helper()
	logs := &capturedAdminLogs{newLine: make(chan string, 64)}
	previous := log.Writer()
	log.SetOutput(logs)
	t.Cleanup(func() { log.SetOutput(previous) })
	return func() []string {
		var lines []string
		for _, line := range logs.drain() {
			if strings.Contains(line, "[GDPR]") {
				lines = append(lines, line)
			}
		}
		return lines
	}
}

func TestAdminRevealReservationEmail(t *testing.T) {
	fx := setupAdminReservation(t)
	gdprLines := captureGdprLines(t)

	resp := AdminRevealReservationEmail(AdminReservationRequest{Id: fx.reservationID, SessionKey: fx.adminKey, Fingerprint: arFingerprint})
	if resp.Email != arUserEmail || resp.Error != "" {
		t.Fatalf("expected owner email %q, got %+v", arUserEmail, resp)
	}
	lines := gdprLines()
	if len(lines) != 1 {
		t.Fatalf("expected one GDPR record, got %q", lines)
	}
	if gdprIdentity(t, lines[0]) != arAdminEmail || !strings.Contains(lines[0], string(fx.reservationID)) {
		t.Fatalf("GDPR record should name the admin and the reservation: %q", lines[0])
	}
	if strings.Contains(lines[0], "[AUTHENTICATION FAILED]") {
		t.Fatalf("successful reveal logged as a failure: %q", lines[0])
	}
}

func TestAdminRevealReservationEmailRejectsNonAdmin(t *testing.T) {
	fx := setupAdminReservation(t)
	gdprLines := captureGdprLines(t)

	resp := AdminRevealReservationEmail(AdminReservationRequest{Id: fx.reservationID, SessionKey: fx.userKey, Fingerprint: arFingerprint})
	if resp.Email != "" || resp.ErrorCode != errcode.AuthFailed {
		t.Fatalf("non-admin got the email: %+v", resp)
	}
	lines := gdprLines()
	if len(lines) != 1 || !strings.Contains(lines[0], "[AUTHENTICATION FAILED]") {
		t.Fatalf("expected one failed GDPR record, got %q", lines)
	}
	if gdprIdentity(t, lines[0]) != arUserEmail {
		t.Fatalf("failed record should name the requester: %q", lines[0])
	}
}

func TestAdminRevealReservationEmailUnknownReservation(t *testing.T) {
	fx := setupAdminReservation(t)
	resp := AdminRevealReservationEmail(AdminReservationRequest{Id: "nope", SessionKey: fx.adminKey, Fingerprint: arFingerprint})
	if resp.Email != "" || resp.ErrorCode != errcode.ReservationNotFound {
		t.Fatalf("expected reservation_not_found, got %+v", resp)
	}
}

func TestAdminAmendReservationKeepsOwner(t *testing.T) {
	fx := setupAdminReservation(t)
	gdprLines := captureGdprLines(t)

	resp := AdminAmendReservation(AdminReservationRequest{Id: fx.reservationID, Size: 3, SessionKey: fx.adminKey, Fingerprint: arFingerprint})
	if resp.Error != "" {
		t.Fatalf("amend failed: %+v", resp)
	}
	if resp.Size != 3 || resp.Confirmed != 1 {
		t.Fatalf("expected size 3 with 1 confirmed, got %+v", resp)
	}
	if resp.Event.Name != "Test event" {
		t.Fatalf("response should name the event, got %+v", resp.Event)
	}
	owner := GetUserReservatoions(UserReservationsRequest{SessionKey: fx.userKey})
	if len(owner) != 1 || owner[0].Size != 3 {
		t.Fatalf("owner should see the amended reservation, got %+v", owner)
	}
	admins := GetUserReservatoions(UserReservationsRequest{SessionKey: fx.adminKey})
	if len(admins) != 0 {
		t.Fatalf("the reservation must not move to the admin, got %+v", admins)
	}
	if lines := gdprLines(); len(lines) != 1 || gdprIdentity(t, lines[0]) != arAdminEmail {
		t.Fatalf("expected one GDPR record naming the admin, got %q", lines)
	}
}

func TestAdminCancelReservation(t *testing.T) {
	fx := setupAdminReservation(t)
	gdprLines := captureGdprLines(t)

	resp := AdminCancelReservation(AdminReservationRequest{Id: fx.reservationID, SessionKey: fx.adminKey, Fingerprint: arFingerprint})
	if resp.Error != "" {
		t.Fatalf("cancel failed: %+v", resp)
	}
	if owner := GetUserReservatoions(UserReservationsRequest{SessionKey: fx.userKey}); len(owner) != 0 {
		t.Fatalf("reservation should be gone, got %+v", owner)
	}
	listed := GetEventReservations(EventRequest{EventID: fx.eventID, SessionKey: fx.adminKey, Fingerprint: arFingerprint})
	if len(listed) != 0 {
		t.Fatalf("event should list no reservations, got %+v", listed)
	}
	if lines := gdprLines(); len(lines) != 1 || gdprIdentity(t, lines[0]) != arAdminEmail {
		t.Fatalf("expected one GDPR record naming the admin, got %q", lines)
	}
}

func TestAdminReservationChangesRejectNonAdmin(t *testing.T) {
	fx := setupAdminReservation(t)

	amend := AdminAmendReservation(AdminReservationRequest{Id: fx.reservationID, Size: 2, SessionKey: fx.userKey, Fingerprint: arFingerprint})
	if amend.ErrorCode != errcode.AuthFailed {
		t.Fatalf("non-admin amend should fail, got %+v", amend)
	}
	cancel := AdminCancelReservation(AdminReservationRequest{Id: fx.reservationID, SessionKey: fx.userKey, Fingerprint: arFingerprint})
	if cancel.ErrorCode != errcode.AuthFailed {
		t.Fatalf("non-admin cancel should fail, got %+v", cancel)
	}
	owner := GetUserReservatoions(UserReservationsRequest{SessionKey: fx.userKey})
	if len(owner) != 1 || owner[0].Size != 1 {
		t.Fatalf("reservation should be unchanged, got %+v", owner)
	}
}

func TestAdminReservationListOmitsEmail(t *testing.T) {
	fx := setupAdminReservation(t)
	listed := GetEventReservations(EventRequest{EventID: fx.eventID, SessionKey: fx.adminKey, Fingerprint: arFingerprint})
	if body := utils.UnloadJSON(listed); strings.Contains(body, arUserEmail) {
		t.Fatalf("reservation list must not carry the owner email: %s", body)
	}
}

func TestAdminReservationRequestValidate(t *testing.T) {
	cases := []struct {
		path  string
		rq    AdminReservationRequest
		field string
	}{
		{adminAmendPath, AdminReservationRequest{Id: "", Size: 1}, "Id"},
		{adminAmendPath, AdminReservationRequest{Id: "x", Size: 0}, "Size"},
		{adminAmendPath, AdminReservationRequest{Id: "x", Size: maxPartySize + 1}, "Size"},
		{adminCancelPath, AdminReservationRequest{Id: "x", Size: 1}, "Size"},
		{"/api/admin/reservation/email", AdminReservationRequest{Id: "  "}, "Id"},
	}
	for _, tc := range cases {
		if fields := tc.rq.Validate(tc.path); fields[tc.field] == "" {
			t.Errorf("%s %+v: expected an error on %s, got %v", tc.path, tc.rq, tc.field, fields)
		}
	}
	ok := AdminReservationRequest{Id: " x ", Size: 2}
	if fields := ok.Validate(adminAmendPath); len(fields) != 0 || ok.Id != "x" {
		t.Errorf("valid amend rejected: %v (%q)", fields, ok.Id)
	}
}
