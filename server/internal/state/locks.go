package state

import "sync"

// State-owned collection locks. These are private to the state package.
// Lock order when taking more than one: eventsMu, reservationsMu, clientsMu.
var (
	clientsMu      sync.RWMutex
	eventsMu       sync.RWMutex
	reservationsMu sync.RWMutex
)
