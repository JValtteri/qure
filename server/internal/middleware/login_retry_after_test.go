package middleware

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/throttle"
)

func TestThrottledLoginSaysWhenToRetry(t *testing.T) {
	clock := useTestLoginThrottle(t)
	registerThrottleTestUser(t, "retry@example", "correct-password")
	for range 3 {
		login("retry@example", "wrong-password")
	}
	clock.Advance(3500 * time.Millisecond)

	got := login("retry@example", "correct-password")
	want := Authentication{
		Error:       "Too many login attempts, try again later",
		ErrorCode:   errcode.TooManyAttempts,
		ErrorParams: map[string]string{"seconds": "7"}, // 6.5s left, rounded up
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("throttled login = %+v, want %+v", got, want)
	}
}

func TestWrongPasswordIsNotReportedAsThrottled(t *testing.T) {
	useTestLoginThrottle(t)
	registerThrottleTestUser(t, "not-yet@example", "correct-password")

	got := login("not-yet@example", "wrong-password")
	if !reflect.DeepEqual(got, Authentication{}) {
		t.Errorf("wrong password = %+v, want the generic empty failure", got)
	}
}

// The throttle counts failures per email as typed, so an unknown email in
// the same throttle state gets exactly the same reply as a known one.
func TestThrottledUnknownEmailMatchesThrottledKnownEmail(t *testing.T) {
	clock := useTestLoginThrottle(t)
	registerThrottleTestUser(t, "throttle-known@example", "correct-password")
	for range 3 {
		login("throttle-known@example", "wrong-password")
		login("throttle-unknown@example", "wrong-password")
	}
	clock.Advance(2 * time.Second)

	known := login("throttle-known@example", "correct-password")
	unknown := login("throttle-unknown@example", "correct-password")
	if known.ErrorCode != errcode.TooManyAttempts {
		t.Fatalf("known email ErrorCode = %q, want %q", known.ErrorCode, errcode.TooManyAttempts)
	}
	if !reflect.DeepEqual(known, unknown) {
		t.Errorf("throttled unknown email %+v differs from throttled known email %+v", unknown, known)
	}
}

func TestFullThrottleTableRefusesWithRetryTime(t *testing.T) {
	clock := &loginTestClock{now: time.Unix(2_000_000, 0)}
	t.Cleanup(SetLoginThrottleForTest(throttle.New(throttle.Settings{
		MaxFailures: 3,
		BaseBackoff: 10 * time.Second,
		MaxBackoff:  60 * time.Second,
		MaxEntries:  2,
	}, clock.Now)))
	for i := range 2 {
		login(fmt.Sprintf("filler-%d@example", i), "wrong-password")
	}
	clock.Advance(time.Minute)

	got := login("untracked@example", "any-password")
	// The fillers are forgotten after IdleFactor * 60s = 4 minutes; one has passed.
	want := Authentication{
		Error:       "Too many login attempts, try again later",
		ErrorCode:   errcode.TooManyAttempts,
		ErrorParams: map[string]string{"seconds": "180"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("login refused by a full table = %+v, want %+v", got, want)
	}
}
