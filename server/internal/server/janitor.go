package server

import (
	"context"
	"log"
	"time"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/utils"
)

// startJanitor runs pass once at once and then every interval, until ctx is
// done. The returned channel receives one value when the janitor has
// stopped, so the shutdown save can wait for a pass that is still running.
// (This package's close helper shadows the builtin, hence no close(done).)
func startJanitor(ctx context.Context, interval time.Duration, pass func()) <-chan struct{} {
	done := make(chan struct{}, 1)
	go func() {
		defer func() { done <- struct{}{} }()
		pass()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				pass()
			}
		}
	}()
	return done
}

// cleanupPass removes expired reservations, events and temporary accounts,
// logs the counts (never emails), and saves the state only when it removed
// something.
func cleanupPass(now utils.Epoch) state.RemovedCounts {
	removed := state.RemoveExpired(now)
	log.Printf("cleanup: removed %d expired reservations, %d expired events and %d expired temporary accounts",
		removed.Reservations, removed.Events, removed.Clients)
	if removed.Any() {
		state.Save(c.GetConfig().DB_FILE_NAME)
	}
	return removed
}

func cleanupInterval() time.Duration {
	return time.Duration(c.GetConfig().CLEANUP_INTERVAL_MINUTES) * time.Minute
}
