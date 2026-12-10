// Package throttle slows down repeated failed attempts against one key, such
// as logins to one account. State is kept in memory only and is bounded in
// size; it never locks a key out permanently.
package throttle

import (
	"sync"
	"time"
)

// IdleFactor sets how long a key's failures are remembered: an entry with no
// failure for IdleFactor * MaxBackoff is forgotten and its counter restarts.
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
	lastFailure time.Time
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

// Allow reports whether an attempt for key may proceed now. It does not
// change the throttle state.
func (t *Throttle) Allow(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	e, found := t.entries[key]
	return !found || !t.now().Before(e.blockedTill)
}

// Failure records a failed attempt for key and starts or extends its
// back-off once the key has MaxFailures consecutive failures.
func (t *Throttle) Failure(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	e, found := t.entries[key]
	if found && t.idle(e, now) {
		*e = entry{}
	}
	if !found {
		t.makeRoomLocked(now)
		e = &entry{}
		t.entries[key] = e
	}
	e.failures++
	e.lastFailure = now
	if e.failures >= t.settings.MaxFailures {
		e.blockedTill = now.Add(t.backoff(e.failures))
	}
}

// Success forgets the failures recorded for key.
func (t *Throttle) Success(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, key)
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

func (t *Throttle) backoff(failures int) time.Duration {
	window := t.settings.BaseBackoff
	for i := t.settings.MaxFailures; i < failures && window < t.settings.MaxBackoff; i++ {
		window *= 2
	}
	return min(window, t.settings.MaxBackoff)
}

func (t *Throttle) idle(e *entry, now time.Time) bool {
	return now.Sub(e.lastFailure) >= IdleFactor*t.settings.MaxBackoff
}

func (t *Throttle) cleanupLocked(now time.Time) {
	for key, e := range t.entries {
		if t.idle(e, now) {
			delete(t.entries, key)
		}
	}
}

// makeRoomLocked frees one slot when the table is full: first idle entries,
// then the oldest entry not in a back-off window, and only if every entry is
// in back-off, the oldest one. Spraying random keys, which each fail once,
// therefore does not evict a key that is being throttled.
func (t *Throttle) makeRoomLocked(now time.Time) {
	if len(t.entries) < t.settings.MaxEntries {
		return
	}
	t.cleanupLocked(now)
	if len(t.entries) < t.settings.MaxEntries {
		return
	}
	var oldestKey, oldestBlockedKey string
	var oldest, oldestBlocked *entry
	for key, e := range t.entries {
		if now.Before(e.blockedTill) {
			if oldestBlocked == nil || e.lastFailure.Before(oldestBlocked.lastFailure) {
				oldestBlockedKey, oldestBlocked = key, e
			}
			continue
		}
		if oldest == nil || e.lastFailure.Before(oldest.lastFailure) {
			oldestKey, oldest = key, e
		}
	}
	if oldest != nil {
		delete(t.entries, oldestKey)
		return
	}
	delete(t.entries, oldestBlockedKey)
}
