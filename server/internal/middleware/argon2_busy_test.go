package middleware

import (
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

// saturateArgon2 caps Argon2id at one operation with no queueing and keeps
// that one slot busy until the test ends.
func saturateArgon2(t *testing.T) {
	t.Helper()
	t.Cleanup(crypt.SetHashConcurrencyForTest(1, 0))
	held := make(chan struct{})
	release := make(chan struct{})
	var once atomic.Bool
	restore := crypt.ObserveHashOperationsForTest(func() {
		if once.CompareAndSwap(false, true) {
			close(held)
			<-release
		}
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		crypt.GenerateHash("hold")
	}()
	<-held
	t.Cleanup(func() {
		close(release)
		<-done
		restore()
	})
}

func TestBusyLoginLooksTheSameForKnownAndUnknownEmails(t *testing.T) {
	state.ResetClients()
	useTestLoginThrottle(t)
	registerThrottleTestUser(t, "busy-known@example", "correct-password")
	saturateArgon2(t)

	known := login("busy-known@example", "correct-password")
	unknown := login("busy-nobody@example", "any-password")
	expectCode(t, known.ErrorCode, errcode.ServerBusy)
	if !reflect.DeepEqual(known, unknown) {
		t.Errorf("busy responses differ: known %+v, unknown %+v", known, unknown)
	}
	if known.Authenticated || known.SessionKey != "" {
		t.Error("busy login authenticated")
	}
}

func TestBusyLoginIsNotCountedAsAFailure(t *testing.T) {
	state.ResetClients()
	useTestLoginThrottle(t)
	registerThrottleTestUser(t, "busy-then-free@example", "correct-password")
	t.Run("busy", func(t *testing.T) {
		saturateArgon2(t)
		for range 5 {
			login("busy-then-free@example", "wrong-password")
		}
	})
	if !login("busy-then-free@example", "correct-password").Authenticated {
		t.Error("busy responses throttled the account")
	}
}

func TestRegisterReportsBusyAndCreatesNoAccount(t *testing.T) {
	state.ResetClients()
	saturateArgon2(t)
	got := Register(RegisterRequest{User: "busy-register@example", Password: "long-enough-password", Fingerprint: "fp"})
	expectCode(t, got.ErrorCode, errcode.ServerBusy)
	if got.SessionKey != "" {
		t.Error("busy registration issued a session")
	}
	if state.ClientEmailExists("busy-register@example") {
		t.Error("busy registration created an account")
	}
}

func TestChangePasswordReportsBusy(t *testing.T) {
	state.ResetClients()
	reg := Register(RegisterRequest{User: "busy-change@example", Password: "long-enough-password", Fingerprint: "fp"})
	saturateArgon2(t)
	got := ChangePassword(PasswordChangeRequest{
		User: "busy-change@example", SessionKey: reg.SessionKey, Fingerprint: "fp",
		Password: "long-enough-password", NewPassword: "another-long-password",
	})
	if got.Success {
		t.Fatal("busy password change succeeded")
	}
	expectCode(t, got.ErrorCode, errcode.ServerBusy)
}

func TestAnonymousReservationReportsBusyAndKeepsNothing(t *testing.T) {
	state.ResetClients()
	state.ResetEvents()
	event := state.EventFromJson(testjson.EventJson)
	event.Draft = false
	eventID, err := state.CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	email := "busy-booker@example.com"
	saturateArgon2(t)

	got := MakeReservation(ReserveRequest{
		User: email, Fingerprint: "fp", Size: 1, EventID: eventID, Timeslot: utils.Epoch(1100),
	})
	expectCode(t, got.ErrorCode, errcode.ServerBusy)
	if got.Id != "" || got.Session != "" {
		t.Errorf("busy reservation returned id %q / a session", got.Id)
	}
	if state.ClientEmailExists(email) {
		t.Error("busy reservation left a temporary client behind")
	}
}
