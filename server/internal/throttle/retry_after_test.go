package throttle

import (
	"fmt"
	"testing"
	"time"
)

func TestReserveAllowedHasNoRetryTime(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)

	retryAfter, ok := th.Reserve("a@example")
	if !ok || retryAfter != 0 {
		t.Fatalf("Reserve() = (%v, %v), want (0, true)", retryAfter, ok)
	}
}

// A key in back-off is told how long is left of its window.
func TestReserveReportsTimeLeftInBackoff(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)
	key := "a@example"
	fail(th, key, 4) // 4th failure: 20s window

	if retryAfter, ok := th.Reserve(key); ok || retryAfter != 20*time.Second {
		t.Fatalf("Reserve() = (%v, %v), want (20s, false)", retryAfter, ok)
	}
	clock.Advance(15 * time.Second)
	if retryAfter, ok := th.Reserve(key); ok || retryAfter != 5*time.Second {
		t.Fatalf("Reserve() 15s later = (%v, %v), want (5s, false)", retryAfter, ok)
	}
}

// Attempts in flight that use up the key's last guess refuse a parallel one;
// it is told the back-off those attempts would start if they all failed.
func TestReserveReportsBackoffOfPendingAttempts(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)
	key := "a@example"
	attempt(th, key)
	attempt(th, key)
	th.Allow(key) // last guess in flight

	if retryAfter, ok := th.Reserve(key); ok || retryAfter != 10*time.Second {
		t.Fatalf("Reserve() = (%v, %v), want (10s, false)", retryAfter, ok)
	}
}

// When a full table refuses an untracked key, it is told when the oldest
// tracked entry will be forgotten and make room.
func TestReserveOnFullTableReportsWhenRoomIsMade(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 3)
	for i := range 3 {
		attempt(th, fmt.Sprintf("tracked-%d@example", i))
		clock.Advance(time.Minute)
	}
	// The oldest entry was last seen 3 minutes ago and is forgotten after
	// IdleFactor * MaxBackoff = 4 minutes.
	if retryAfter, ok := th.Reserve("new@example"); ok || retryAfter != time.Minute {
		t.Fatalf("Reserve() = (%v, %v), want (1m, false)", retryAfter, ok)
	}
	clock.Advance(time.Minute)
	if _, ok := th.Reserve("new@example"); !ok {
		t.Fatalf("new key refused once the reported retry time had passed")
	}
}
