package state

import "sync"

// State-owned collection locks. These are private to the state package.
// Lock order when taking more than one: eventsMu, reservationsMu, clientsMu.
// settingsMu (settings.go) is a leaf lock: it may be taken while holding any
// of these, and no other lock is taken while holding it.
var (
	clientsMu      sync.RWMutex
	eventsMu       sync.RWMutex
	reservationsMu sync.RWMutex
)

// lockAllStateRead takes every collection read lock in the fixed lock order.
func lockAllStateRead() func() {
	eventsMu.RLock()
	reservationsMu.RLock()
	clientsMu.RLock()
	return func() {
		clientsMu.RUnlock()
		reservationsMu.RUnlock()
		eventsMu.RUnlock()
	}
}

// lockAllStateWrite takes every collection write lock in the fixed lock order.
func lockAllStateWrite() func() {
	eventsMu.Lock()
	reservationsMu.Lock()
	clientsMu.Lock()
	return func() {
		clientsMu.Unlock()
		reservationsMu.Unlock()
		eventsMu.Unlock()
	}
}
