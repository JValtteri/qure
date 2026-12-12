package state

import (
	"io"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
)

// A settings change saved while another save is running must still reach
// the GOB file: SaveAndWait waits for the running save, then saves again.
func TestSaveAndWaitPersistsAfterARunningSave(t *testing.T) {
	ResetSettings()
	t.Cleanup(ResetSettings)
	filename := filepath.Join(t.TempDir(), "db.gob")
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	original := encodeGob
	encodeGob = func(w io.Writer, clients map[crypt.ID]*model.Client, events map[crypt.ID]model.Event, reservations map[crypt.ID]model.Reservation, fingerprintSecret []byte, settings *model.SystemSettings) error {
		first := false
		once.Do(func() { first = true })
		if first {
			close(started)
			<-release
		}
		return original(w, clients, events, reservations, fingerprintSecret, settings)
	}
	t.Cleanup(func() { encodeGob = original })

	runningDone := make(chan struct{})
	go func() {
		Save(filename)
		close(runningDone)
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("running save never started")
	}

	updated := GetSettings()
	updated.TimeslotIncrementMinutes = 45
	UpdateSettings(updated)
	waitDone := make(chan struct{})
	go func() {
		SaveAndWait(filename)
		close(waitDone)
	}()
	select {
	case <-waitDone:
		t.Fatal("SaveAndWait returned while another save was running")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	for _, done := range []chan struct{}{runningDone, waitDone} {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("save did not finish")
		}
	}

	ResetSettings()
	Load(filename)
	if got := GetSettings().TimeslotIncrementMinutes; got != 45 {
		t.Fatalf("increment after reload: got %d, want 45", got)
	}
}
