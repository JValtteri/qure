package state

import (
	"bytes"
	"encoding/gob"
	"path/filepath"
	"sync"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/saveload"
	"github.com/JValtteri/qure/server/internal/state/model"
)

func resetSettingsState(t *testing.T) {
	t.Helper()
	ResetSettings()
	t.Cleanup(ResetSettings)
}

func TestSettingsDefaultToTwentyMinuteIncrement(t *testing.T) {
	resetSettingsState(t)
	if got := GetSettings().TimeslotIncrementMinutes; got != 20 {
		t.Fatalf("default increment: got %d, want 20", got)
	}
}

func TestUpdatedSettingsAreReadBack(t *testing.T) {
	resetSettingsState(t)
	UpdateSettings(model.SystemSettings{TimeslotIncrementMinutes: 45})
	if got := GetSettings().TimeslotIncrementMinutes; got != 45 {
		t.Fatalf("increment after update: got %d, want 45", got)
	}
}

func TestSavedSettingsSurviveReload(t *testing.T) {
	resetSettingsState(t)
	UpdateSettings(model.SystemSettings{TimeslotIncrementMinutes: 35})
	filename := filepath.Join(t.TempDir(), "db.gob")
	Save(filename)

	ResetSettings()
	Load(filename)

	if got := GetSettings().TimeslotIncrementMinutes; got != 35 {
		t.Fatalf("increment after reload: got %d, want 35", got)
	}
}

// preSettingsStore has the fields of a DB file written before settings existed.
// GOB matches fields by name, so this encodes exactly such a file.
type preSettingsStore struct {
	Clients           map[crypt.ID]*model.Client
	Events            map[crypt.ID]model.Event
	Reservations      map[crypt.ID]model.Reservation
	FingerprintSecret []byte
}

func TestFileSavedBeforeSettingsLoadsWithDefaults(t *testing.T) {
	resetSettingsState(t)
	resetReservationState(t)
	UpdateSettings(model.SystemSettings{TimeslotIncrementMinutes: 55})

	var encoded bytes.Buffer
	legacy := preSettingsStore{
		Clients:      map[crypt.ID]*model.Client{},
		Events:       map[crypt.ID]model.Event{},
		Reservations: map[crypt.ID]model.Reservation{},
	}
	if err := gob.NewEncoder(&encoded).Encode(legacy); err != nil {
		t.Fatalf("encode legacy store: %v", err)
	}
	filename := filepath.Join(t.TempDir(), "legacy.gob")
	if err := saveload.WriteGobFile(filename, encoded.Bytes()); err != nil {
		t.Fatalf("WriteGobFile: %v", err)
	}

	Load(filename)

	if got := GetSettings().TimeslotIncrementMinutes; got != 20 {
		t.Fatalf("increment after legacy load: got %d, want default 20", got)
	}
}

// Concurrent partial updates must not undo each other: each one reads and
// writes the settings under one lock.
func TestModifySettingsIsAtomic(t *testing.T) {
	resetSettingsState(t)
	const updates = 200
	var wg sync.WaitGroup
	for i := 0; i < updates; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ModifySettings(func(s *model.SystemSettings) { s.MaxSeatsPerUser++ })
		}()
	}
	wg.Wait()
	if got := GetSettings().MaxSeatsPerUser; got != updates {
		t.Fatalf("seat limit after %d increments: got %d", updates, got)
	}
}

func TestModifySettingsReturnsTheStoredSettings(t *testing.T) {
	resetSettingsState(t)
	got := ModifySettings(func(s *model.SystemSettings) { s.TimeslotIncrementMinutes = 15 })
	if got != GetSettings() || got.TimeslotIncrementMinutes != 15 {
		t.Fatalf("returned %+v, stored %+v", got, GetSettings())
	}
}
