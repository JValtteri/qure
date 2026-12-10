package middleware

import (
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/throttle"
)

type loginTestClock struct{ now time.Time }

func (c *loginTestClock) Now() time.Time          { return c.now }
func (c *loginTestClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

// useTestLoginThrottle installs a fresh login throttle (3 failures, 10s base,
// 60s cap) driven by a manual clock, so tests never sleep.
func useTestLoginThrottle(t *testing.T) *loginTestClock {
	t.Helper()
	clock := &loginTestClock{now: time.Unix(2_000_000, 0)}
	restore := SetLoginThrottleForTest(throttle.New(throttle.Settings{
		MaxFailures: 3,
		BaseBackoff: 10 * time.Second,
		MaxBackoff:  60 * time.Second,
		MaxEntries:  100,
	}, clock.Now))
	t.Cleanup(restore)
	return clock
}

// countHashComparisons counts Argon2id comparisons made during the test.
func countHashComparisons(t *testing.T) *atomic.Int64 {
	t.Helper()
	var count atomic.Int64
	t.Cleanup(crypt.ObserveHashOperationsForTest(func() { count.Add(1) }))
	return &count
}

func registerThrottleTestUser(t *testing.T, email string, password crypt.Key) {
	t.Helper()
	reg := Register(RegisterRequest{User: email, Password: password, Fingerprint: "0.0.0.0"})
	if reg.Error != "" {
		t.Fatalf("register %v: %v", email, reg.Error)
	}
}

func login(email string, password crypt.Key) Authentication {
	return Login(LoginRequest{User: email, Password: password, Fingerprint: "0.0.0.0"})
}

func TestUnknownEmailLoginMatchesWrongPassword(t *testing.T) {
	useTestLoginThrottle(t)
	registerThrottleTestUser(t, "parity-known@example", "correct-password")
	comparisons := countHashComparisons(t)

	unknown := login("parity-unknown@example", "some-password")
	if got := comparisons.Swap(0); got != 1 {
		t.Errorf("unknown email ran %d hash comparisons, want 1", got)
	}
	wrong := login("parity-known@example", "wrong-password")
	if got := comparisons.Swap(0); got != 1 {
		t.Errorf("wrong password ran %d hash comparisons, want 1", got)
	}
	if !reflect.DeepEqual(unknown, wrong) {
		t.Errorf("unknown email response %+v differs from wrong password response %+v", unknown, wrong)
	}
	if unknown.Authenticated {
		t.Errorf("unknown email authenticated")
	}
}

func TestLoginThrottledAfterRepeatedFailures(t *testing.T) {
	useTestLoginThrottle(t)
	registerThrottleTestUser(t, "throttled@example", "correct-password")
	comparisons := countHashComparisons(t)

	for range 3 {
		login("throttled@example", "wrong-password")
	}
	comparisons.Store(0)
	got := login("throttled@example", "correct-password")
	if got.Authenticated {
		t.Errorf("correct password authenticated during the back-off window")
	}
	if got.SessionKey != "" {
		t.Errorf("throttled login issued a session")
	}
	if n := comparisons.Load(); n != 0 {
		t.Errorf("throttled login ran %d hash comparisons, want 0", n)
	}
	wrong := login("throttled@example", "wrong-password")
	if !reflect.DeepEqual(got, wrong) {
		t.Errorf("throttled response %+v differs from a failed login %+v", got, wrong)
	}
}

func TestUnknownEmailIsThrottledLikeKnownOne(t *testing.T) {
	useTestLoginThrottle(t)
	comparisons := countHashComparisons(t)

	for range 3 {
		login("throttled-unknown@example", "any-password")
	}
	comparisons.Store(0)
	login("throttled-unknown@example", "any-password")
	if n := comparisons.Load(); n != 0 {
		t.Errorf("throttled unknown email ran %d hash comparisons, want 0", n)
	}
}

func TestLoginThrottleBacksOffAndResetsOnSuccess(t *testing.T) {
	clock := useTestLoginThrottle(t)
	registerThrottleTestUser(t, "backoff@example", "correct-password")

	for range 3 {
		login("backoff@example", "wrong-password")
	}
	clock.Advance(10 * time.Second)
	login("backoff@example", "wrong-password") // 4th failure: 20s window
	clock.Advance(10 * time.Second)
	if login("backoff@example", "correct-password").Authenticated {
		t.Fatalf("back-off window did not grow after a further failure")
	}
	clock.Advance(10 * time.Second)
	if !login("backoff@example", "correct-password").Authenticated {
		t.Fatalf("correct password rejected after the back-off window")
	}

	// The success reset the counter: two failures don't throttle again.
	login("backoff@example", "wrong-password")
	login("backoff@example", "wrong-password")
	if !login("backoff@example", "correct-password").Authenticated {
		t.Errorf("failure counter was not reset by a successful login")
	}
}

func TestLoginThrottleIsPerAccount(t *testing.T) {
	useTestLoginThrottle(t)
	registerThrottleTestUser(t, "victim@example", "correct-password")
	registerThrottleTestUser(t, "bystander@example", "correct-password")

	for range 5 {
		login("victim@example", "wrong-password")
	}
	if !login("bystander@example", "correct-password").Authenticated {
		t.Errorf("throttling one account blocked another account's login")
	}
}
