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

// attempt runs one complete failed attempt the way a caller does: Allow
// reserves it, Failure settles it.
func attempt(th *Throttle, key string) bool {
	if !th.Allow(key) {
		return false
	}
	th.Failure(key)
	return true
}

// Spraying new keys must not evict a victim whose failures are still below
// the threshold: otherwise each full sweep would hand the attacker fresh
// guesses against the victim.
func TestSprayingNewKeysDoesNotResetRecordedFailures(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 50)

	attempt(th, "victim@example")
	attempt(th, "victim@example")
	for i := range 200 {
		clock.Advance(time.Millisecond)
		attempt(th, fmt.Sprintf("spray-%d@example", i))
	}
	attempt(th, "victim@example")
	if th.Allow("victim@example") {
		t.Fatalf("victim allowed after 3 failures: spraying reset its counter")
	}
}

// A table full of keys with recorded failures refuses to track a new key,
// and so refuses its attempt, rather than evicting a tracked key.
func TestFullTableRefusesNewKeys(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 3)
	for i := range 3 {
		attempt(th, fmt.Sprintf("tracked-%d@example", i))
	}

	if th.Allow("new@example") {
		t.Fatalf("full table allowed an untracked key")
	}
	if th.Len() != 3 {
		t.Fatalf("Len() = %d, want the 3 tracked keys kept", th.Len())
	}

	clock.Advance(IdleFactor*60*time.Second + time.Second)
	if !th.Allow("new@example") {
		t.Fatalf("new key refused after the tracked keys went idle")
	}
}

// ReserveTracked tells a refusal because the table is full apart from a
// refusal of a tracked key in back-off.
func TestReserveTrackedReportsFullTable(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 1)
	fail(th, "tracked@example", 3)

	if _, ok, tracked := th.ReserveTracked("tracked@example"); ok || !tracked {
		t.Errorf("key in back-off: ok=%v tracked=%v, want refused but tracked", ok, tracked)
	}
	if _, ok, tracked := th.ReserveTracked("new@example"); ok || tracked {
		t.Errorf("new key with a full table: ok=%v tracked=%v, want refused and untracked", ok, tracked)
	}
}

// Parallel attempts each reserve a guess at Allow time, so they cannot
// together exceed the failures left before back-off.
func TestPendingAttemptsCountAgainstTheBudget(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)
	key := "a@example"

	for i := range 3 {
		if !th.Allow(key) {
			t.Fatalf("attempt %d refused, want 3 parallel attempts allowed", i+1)
		}
	}
	if th.Allow(key) {
		t.Fatalf("4th parallel attempt allowed with 3 still pending")
	}
}

func TestOnlyOnePendingAttemptAtTheThreshold(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)
	key := "a@example"
	attempt(th, key)
	attempt(th, key)

	if !th.Allow(key) {
		t.Fatalf("last guess before back-off refused")
	}
	if th.Allow(key) {
		t.Fatalf("second parallel attempt allowed on the last guess")
	}
	th.Failure(key)
	if th.Allow(key) {
		t.Fatalf("allowed during back-off")
	}

	// After the window, one guess at a time.
	clock.Advance(10 * time.Second)
	if !th.Allow(key) {
		t.Fatalf("refused after the back-off window")
	}
	if th.Allow(key) {
		t.Fatalf("second parallel attempt allowed after the back-off window")
	}
}

func TestAbandonReleasesAPendingAttempt(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)
	key := "a@example"
	attempt(th, key)
	attempt(th, key)

	th.Allow(key)
	th.Abandon(key)
	if !th.Allow(key) {
		t.Fatalf("abandoned attempt still holds the last guess")
	}
	th.Abandon(key)
	attempt(th, key)
	if th.Allow(key) {
		t.Fatalf("abandon cleared the recorded failures")
	}
}

func TestSettledFirstAttemptLeavesNoEntry(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)

	th.Allow("abandoned@example")
	th.Abandon("abandoned@example")
	th.Allow("succeeded@example")
	th.Success("succeeded@example")
	if th.Len() != 0 {
		t.Fatalf("Len() = %d after settled attempts with no failures, want 0", th.Len())
	}
}

// A pending attempt that is never settled (a caller bug) must not lock the
// key out for good: it is forgotten with the rest of an idle entry.
func TestUnsettledPendingAttemptsExpire(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000_000, 0)}
	th := newTestThrottle(clock, 100)
	key := "a@example"
	for range 3 {
		th.Allow(key)
	}

	clock.Advance(IdleFactor*60*time.Second + time.Second)
	if !th.Allow(key) {
		t.Fatalf("unsettled pending attempts locked the key out")
	}
}
