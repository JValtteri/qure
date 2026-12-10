package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
	ware "github.com/JValtteri/qure/server/internal/middleware"
)

// countArgon2Operations counts every Argon2id hash or comparison made while
// the test runs.
func countArgon2Operations(t *testing.T) *atomic.Int64 {
	t.Helper()
	var count atomic.Int64
	t.Cleanup(crypt.ObserveHashOperationsForTest(func() { count.Add(1) }))
	return &count
}

// anonymousRequest is a request as a browser without a session sends it: it
// has a remote address and headers, so the server senses a fingerprint.
func anonymousRequest(path string, body string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("User-Agent", "test-browser")
	return request
}

func TestAnonymousEventListDoesNoArgon2Work(t *testing.T) {
	state.ResetEvents()
	if _, err := state.CreateEvent(state.EventFromJson(testjson.EventJson)); err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	ops := countArgon2Operations(t)

	for _, body := range []string{"", "{}"} {
		response := httptest.NewRecorder()
		getEvents(response, anonymousRequest("/api/events", body))
		if response.Code != http.StatusOK {
			t.Fatalf("event list status %d: %s", response.Code, response.Body.String())
		}
	}
	if got := ops.Load(); got != 0 {
		t.Errorf("anonymous event list ran %d Argon2id operations, want 0", got)
	}
}

func TestLoginReportsBusyWhenArgon2IsSaturated(t *testing.T) {
	state.ResetClients()
	cookieTestUser(t, "busy-login@example.com")
	t.Cleanup(crypt.SetHashConcurrencyForTest(1, 0))
	hold := holdArgon2Slot(t)
	defer hold()

	for _, email := range []string{"busy-login@example.com", "busy-unknown@example.com"} {
		response := httptest.NewRecorder()
		loginUser(response, anonymousRequest("/api/user/login", loginBody(email, cookieTestPassword)))
		var auth ware.Authentication
		if err := utils.LoadJSON(response.Body.Bytes(), &auth); err != nil {
			t.Fatalf("decoding login response: %v", err)
		}
		if auth.Authenticated || auth.ErrorCode != errcode.ServerBusy {
			t.Errorf("%v: got %+v, want a %v failure", email, auth, errcode.ServerBusy)
		}
		assertNoSessionCookie(t, response)
	}
}

// holdArgon2Slot occupies one Argon2id slot until the returned function runs.
// (The package defines its own close, so the channels are signalled by send.)
func holdArgon2Slot(t *testing.T) func() {
	t.Helper()
	held := make(chan struct{}, 1)
	release := make(chan struct{}, 1)
	var once atomic.Bool
	restore := crypt.ObserveHashOperationsForTest(func() {
		if once.CompareAndSwap(false, true) {
			held <- struct{}{}
			<-release
		}
	})
	done := make(chan struct{}, 1)
	go func() {
		crypt.GenerateHash("hold")
		done <- struct{}{}
	}()
	<-held
	return func() {
		release <- struct{}{}
		<-done
		restore()
	}
}
