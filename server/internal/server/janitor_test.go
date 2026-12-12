package server

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

func resetJanitorState(t *testing.T) string {
	t.Helper()
	reset := func() {
		state.ResetEvents()
		state.ResetClients()
		state.ResetReservations()
		state.ResetSettings()
	}
	reset()
	t.Cleanup(reset)
	filename := filepath.Join(t.TempDir(), "db.gob")
	t.Cleanup(c.SetDBFileNameForTest(filename))
	return filename
}

func TestCleanupPassSavesOnlyWhenItRemovedSomething(t *testing.T) {
	filename := resetJanitorState(t)
	const end utils.Epoch = 5000
	if _, err := state.CreateEvent(model.Event{Name: "old", DtStart: 1000, DtEnd: end,
		Timeslots: map[utils.Epoch]model.Timeslot{}}); err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	retention := state.GetSettings().RetentionSeconds

	if removed := cleanupPass(end + retention); removed.Any() {
		t.Fatalf("removed before expiry: %+v", removed)
	}
	if _, err := os.Stat(filename); !os.IsNotExist(err) {
		t.Fatalf("a pass that removed nothing saved the state: %v", err)
	}

	if removed := cleanupPass(end + retention + 1); removed.Events != 1 {
		t.Fatalf("removed: %+v", removed)
	}
	if _, err := os.Stat(filename); err != nil {
		t.Fatalf("a pass that removed something did not save: %v", err)
	}
}

// A pass that removes only an expired temporary account still saves, so the
// removal survives a restart.
func TestCleanupPassSavesAfterRemovingOnlyATemporaryAccount(t *testing.T) {
	filename := resetJanitorState(t)
	client, err := state.NewClient("guest", "guest@example.com", "generated", true)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	removed := cleanupPass(client.ExpiresDt + 1)
	if removed.Clients != 1 || removed.Reservations != 0 || removed.Events != 0 {
		t.Fatalf("removed: %+v", removed)
	}
	if _, err := os.Stat(filename); err != nil {
		t.Fatalf("a pass that removed an account did not save: %v", err)
	}
}

func TestJanitorRunsAtStartupAndStopsOnShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var passes atomic.Int32
	done := startJanitor(ctx, time.Hour, func() { passes.Add(1) })

	deadline := time.Now().Add(2 * time.Second)
	for passes.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if passes.Load() != 1 {
		t.Fatalf("startup passes: got %d, want 1", passes.Load())
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("janitor did not stop on shutdown")
	}
}

func TestJanitorRunsPeriodically(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var passes atomic.Int32
	done := startJanitor(ctx, 10*time.Millisecond, func() { passes.Add(1) })

	deadline := time.Now().Add(2 * time.Second)
	for passes.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if passes.Load() < 3 {
		t.Fatalf("periodic passes: got %d, want at least 3", passes.Load())
	}
	cancel()
	<-done
}
