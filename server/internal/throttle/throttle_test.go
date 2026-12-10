package throttle

import (
	"fmt"
	"testing"
	"time"
)

// fakeClock is a manually advanced clock, so tests never sleep.
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time          { return c.now }
func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func newTestThrottle(clock *fakeClock, maxEntries int) *Throttle {
	return New(Settings{
		MaxFailures: 3,
		BaseBackoff: 10 * time.Second,
		MaxBackoff:  60 * time.Second,
		MaxEntries:  maxEntries,
	}, clock.Now)
}

func fail(th *Throttle, key string, times int) {
	for range times {
		th.Failure(key)
	}
}

func TestAllowsUntilMaxFailures(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)

	fail(th, "a@example", 2)
	if !th.Allow("a@example") {
		t.Fatalf("throttled after 2 failures, want allowed below MaxFailures=3")
	}
	th.Failure("a@example")
	if th.Allow("a@example") {
		t.Fatalf("allowed after 3 failures, want throttled")
	}
}

func TestBackoffGrowsUpToCap(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)
	key := "a@example"
	fail(th, key, 2)

	// Windows after the 3rd, 4th, ... failure: 10s, 20s, 40s, then capped at 60s.
	for _, seconds := range []int{10, 20, 40, 60, 60} {
		window := time.Duration(seconds) * time.Second
		th.Failure(key)
		clock.Advance(window - time.Second)
		if th.Allow(key) {
			t.Fatalf("allowed 1s before the end of a %v window", window)
		}
		clock.Advance(time.Second)
		if !th.Allow(key) {
			t.Fatalf("still throttled at the end of a %v window", window)
		}
	}
}

func TestSuccessResetsCounter(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)
	key := "a@example"

	fail(th, key, 5)
	clock.Advance(time.Hour)
	if !th.Allow(key) {
		t.Fatalf("throttled after the window passed")
	}
	th.Success(key)
	fail(th, key, 2)
	if !th.Allow(key) {
		t.Fatalf("throttled after 2 failures following a success, want counter reset")
	}
}

func TestKeysAreIndependent(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)

	fail(th, "a@example", 10)
	if !th.Allow("b@example") {
		t.Fatalf("failures on one key throttled another")
	}
}

func TestSizeIsBounded(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 50)

	for i := range 1000 {
		th.Failure(fmt.Sprintf("random-%d@example", i))
		if th.Len() > 50 {
			t.Fatalf("Len() = %d after %d keys, want at most 50", th.Len(), i+1)
		}
	}
}

func TestFullTableKeepsMostRecentlyFailingKey(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 50)

	for i := range 49 {
		th.Failure(fmt.Sprintf("old-%d@example", i))
	}
	clock.Advance(time.Second)
	fail(th, "target@example", 3)
	for i := range 20 {
		clock.Advance(time.Millisecond)
		th.Failure(fmt.Sprintf("spray-%d@example", i))
	}
	if th.Allow("target@example") {
		t.Fatalf("spraying random keys evicted the throttled target")
	}
}

func TestIdleEntriesAreCleanedUp(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)

	for i := range 10 {
		th.Failure(fmt.Sprintf("idle-%d@example", i))
	}
	clock.Advance(IdleFactor*60*time.Second + time.Second)
	th.Failure("fresh@example")
	th.Cleanup()
	if th.Len() != 1 {
		t.Fatalf("Len() = %d after idle period, want only the fresh entry", th.Len())
	}
}

func TestIdleEntryForgetsFailures(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)
	key := "a@example"

	fail(th, key, 6)
	clock.Advance(IdleFactor*60*time.Second + time.Second)
	th.Failure(key)
	if !th.Allow(key) {
		t.Fatalf("one failure after a long idle period throttled the key")
	}
}
