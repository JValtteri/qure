// Package throttle slows down repeated failed attempts against one key, such
// as logins to one account. State is kept in memory only and is bounded in
// size; it never locks a key out permanently.
//
// An attempt is reserved with Allow and then settled with exactly one of
// Failure, Success or Abandon. A reserved attempt counts against the key's
// remaining guesses until it is settled, so parallel attempts cannot together
// exceed the failures allowed before back-off.
package throttle

import (
	"sync"
	"time"
)

// IdleFactor sets how long a key's state is remembered: an entry with no
// activity (attempt or failure) for IdleFactor * MaxBackoff is forgotten and
// its counters restart. This also releases attempts that were reserved but,
// by a caller bug, never settled.
const IdleFactor = 4

// Settings configures a Throttle.
type Settings struct {
	MaxFailures int           // consecutive failures allowed before back-off starts
	BaseBackoff time.Duration // back-off after the MaxFailures-th failure; doubles on each further failure
	MaxBackoff  time.Duration // cap for the back-off window
	MaxEntries  int           // most keys tracked at once
}

type entry struct {
	failures    int
	pending     int // attempts allowed but not yet settled
	lastSeen    time.Time
	blockedTill time.Time
}

// Throttle counts consecutive failures per key. It is safe for concurrent use.
type Throttle struct {
	mu       sync.Mutex
	settings Settings
	now      func() time.Time
	entries  map[string]*entry
}

// New returns a Throttle that reads time from now. Non-positive settings fall
// back to the smallest sensible value.
func New(settings Settings, now func() time.Time) *Throttle {
	settings.MaxFailures = max(settings.MaxFailures, 1)
	settings.BaseBackoff = max(settings.BaseBackoff, time.Second)
	settings.MaxBackoff = max(settings.MaxBackoff, settings.BaseBackoff)
	settings.MaxEntries = max(settings.MaxEntries, 1)
	return &Throttle{
		settings: settings,
		now:      now,
		entries:  make(map[string]*entry),
	}
}

// Allow reports whether an attempt for key may proceed now and, if so,
// reserves it: the caller must settle it with Failure, Success or Abandon.
//
// An attempt is refused while the key is in a back-off window, and while the
// attempts already in flight use up the key's remaining guesses: the failures
// left before back-off starts, or a single guess once a back-off window has
// passed.
//
// An untracked key is refused when the table is full of keys that have
// recorded failures or attempts in flight (see entryForLocked). This fails
// closed: it can stop accounts not yet tracked from logging in while an
// attacker keeps the table full, but the alternatives are worse. Evicting a
// tracked key would reset its failures and hand the attacker fresh guesses
// against it, and letting an untracked key through would give unlimited
// guesses against any account not yet in the table. Raising MaxEntries makes
// filling the table more expensive.
func (t *Throttle) Allow(key string) bool {
	_, ok := t.Reserve(key)
	return ok
}

// Reserve is Allow that also says, when the attempt is refused, how long to
// wait before trying again: what is left of the key's back-off window; the
// back-off its attempts in flight would start if they all failed; or, when
// the table is full, the time until the oldest tracked entry is forgotten
// and makes room. retryAfter is zero when the attempt is allowed.
func (t *Throttle) Reserve(key string) (retryAfter time.Duration, ok bool) {
	retryAfter, ok, _ = t.ReserveTracked(key)
	return retryAfter, ok
}

// ReserveTracked is Reserve that also says whether the key could be
// tracked: tracked is false (and ok false) only when the key is untracked
// and the table is full. A caller with another way to throttle the attempt
// can then fall back to it instead of refusing.
func (t *Throttle) ReserveTracked(key string) (retryAfter time.Duration, ok, tracked bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	e := t.entryForLocked(key, now)
	if e == nil {
		return t.untilRoomLocked(now), false, false
	}
	retryAfter, ok = t.reserveLocked(e, now)
	return retryAfter, ok, true
}

func (t *Throttle) reserveLocked(e *entry, now time.Time) (retryAfter time.Duration, ok bool) {
	if now.Before(e.blockedTill) {
		return e.blockedTill.Sub(now), false
	}
	if e.pending >= t.guessesLeftLocked(e) {
		return t.backoffLocked(e.failures + e.pending), false
	}
	e.pending++
	e.lastSeen = now
	return 0, true
}

// Failure settles a reserved attempt for key as failed, and starts or extends
// its back-off once the key has MaxFailures consecutive failures. A failure
// for an untracked key is recorded only if there is room for it.
func (t *Throttle) Failure(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	e := t.entryForLocked(key, now)
	if e == nil {
		return
	}
	e.pending = max(e.pending-1, 0)
	e.failures++
	e.lastSeen = now
	if e.failures >= t.settings.MaxFailures {
		e.blockedTill = now.Add(t.backoffLocked(e.failures))
	}
}

// Success settles a reserved attempt for key as successful and forgets the
// failures recorded for key.
func (t *Throttle) Success(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, key)
}

// Abandon settles a reserved attempt for key without an outcome, for example
// when the attempt could not be checked because the server was busy. It does
// not count as a failure.
func (t *Throttle) Abandon(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	e, found := t.entries[key]
	if !found {
		return
	}
	e.pending = max(e.pending-1, 0)
	t.forgetIfEmptyLocked(key, e)
}

// Cleanup removes entries that have been idle long enough to be forgotten.
func (t *Throttle) Cleanup() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cleanupLocked(t.now())
}

// Len returns the number of tracked keys.
func (t *Throttle) Len() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.entries)
}

// entryForLocked returns key's entry, reset if it has gone idle, or a new
// entry if there is room for one. It returns nil when the key is untracked
// and the table is full.
func (t *Throttle) entryForLocked(key string, now time.Time) *entry {
	if e, found := t.entries[key]; found {
		if t.idleLocked(e, now) {
			*e = entry{}
		}
		return e
	}
	if !t.makeRoomLocked(now) {
		return nil
	}
	e := &entry{lastSeen: now}
	t.entries[key] = e
	return e
}

// guessesLeftLocked is how many attempts e may have in flight: the failures
// left before back-off, or one once back-off has started.
func (t *Throttle) guessesLeftLocked(e *entry) int {
	return max(t.settings.MaxFailures-e.failures, 1)
}

// forgetIfEmptyLocked drops an entry that holds nothing worth remembering.
func (t *Throttle) forgetIfEmptyLocked(key string, e *entry) {
	if e.failures == 0 && e.pending == 0 {
		delete(t.entries, key)
	}
}

func (t *Throttle) backoffLocked(failures int) time.Duration {
	window := t.settings.BaseBackoff
	for i := t.settings.MaxFailures; i < failures && window < t.settings.MaxBackoff; i++ {
		window *= 2
	}
	return min(window, t.settings.MaxBackoff)
}

// untilRoomLocked is how long until the oldest tracked entry goes idle and
// can be forgotten to make room for a new key. Call it only after
// makeRoomLocked has failed, so no entry is idle yet.
func (t *Throttle) untilRoomLocked(now time.Time) time.Duration {
	var oldest time.Time
	for _, e := range t.entries {
		if oldest.IsZero() || e.lastSeen.Before(oldest) {
			oldest = e.lastSeen
		}
	}
	return max(oldest.Add(IdleFactor*t.settings.MaxBackoff).Sub(now), time.Second)
}

func (t *Throttle) idleLocked(e *entry, now time.Time) bool {
	return now.Sub(e.lastSeen) >= IdleFactor*t.settings.MaxBackoff
}

func (t *Throttle) cleanupLocked(now time.Time) {
	for key, e := range t.entries {
		if t.idleLocked(e, now) {
			delete(t.entries, key)
		}
	}
}

// makeRoomLocked reports whether there is room for one more entry, freeing
// one if needed. Only idle entries and entries with no failures and no
// attempt in flight are dropped, the oldest first; an entry with recorded
// failures or a pending attempt is never evicted, so spraying new keys
// cannot reset a key being guessed at.
func (t *Throttle) makeRoomLocked(now time.Time) bool {
	if len(t.entries) < t.settings.MaxEntries {
		return true
	}
	t.cleanupLocked(now)
	if len(t.entries) < t.settings.MaxEntries {
		return true
	}
	var oldestKey string
	var oldest *entry
	for key, e := range t.entries {
		if e.failures > 0 || e.pending > 0 {
			continue
		}
		if oldest == nil || e.lastSeen.Before(oldest.lastSeen) {
			oldestKey, oldest = key, e
		}
	}
	if oldest == nil {
		return false
	}
	delete(t.entries, oldestKey)
	return true
}
