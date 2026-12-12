package state

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/saveload"
	"github.com/JValtteri/qure/server/internal/state/model"
)

func TestConcurrentSaveSkipsDuplicate(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "db.gob")
	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	original := encodeGob
	encodeGob = func(w io.Writer, clients map[crypt.ID]*model.Client, events map[crypt.ID]model.Event, reservations map[crypt.ID]model.Reservation, fingerprintSecret []byte, settings *model.SystemSettings) error {
		calls.Add(1)
		close(started)
		<-release
		return original(w, clients, events, reservations, fingerprintSecret, settings)
	}
	t.Cleanup(func() { encodeGob = original })

	firstDone := make(chan struct{})
	go func() {
		Save(filename)
		close(firstDone)
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("first save never started")
	}

	secondDone := make(chan struct{})
	go func() {
		Save(filename)
		close(secondDone)
	}()
	select {
	case <-secondDone:
	case <-time.After(5 * time.Second):
		t.Fatal("duplicate save did not return at once")
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("expected one encode, got %d", got)
	}
	if _, err := os.Stat(filename); !os.IsNotExist(err) {
		t.Fatalf("duplicate save wrote to the GOB file: %v", err)
	}

	close(release)
	select {
	case <-firstDone:
	case <-time.After(5 * time.Second):
		t.Fatal("first save did not finish")
	}
	if _, err := os.Stat(filename); err != nil {
		t.Fatalf("first save did not write the GOB file: %v", err)
	}
}

func TestSaveHoldsAllLocksWhileEncoding(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "db.gob")
	original := encodeGob
	locksHeld := false
	encodeGob = func(w io.Writer, clients map[crypt.ID]*model.Client, events map[crypt.ID]model.Event, reservations map[crypt.ID]model.Reservation, fingerprintSecret []byte, settings *model.SystemSettings) error {
		locksHeld = allStateReadLocksHeld()
		return original(w, clients, events, reservations, fingerprintSecret, settings)
	}
	t.Cleanup(func() { encodeGob = original })

	Save(filename)
	if !locksHeld {
		t.Fatal("encode ran without every state read lock held")
	}
}

func TestFailedEncodeKeepsPreviousDBFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "db.gob")
	const previous = "previous database contents"
	if err := os.WriteFile(filename, []byte(previous), 0o600); err != nil {
		t.Fatal(err)
	}
	original := encodeGob
	encodeGob = func(io.Writer, map[crypt.ID]*model.Client, map[crypt.ID]model.Event, map[crypt.ID]model.Reservation, []byte, *model.SystemSettings) error {
		return errors.New("encode failed")
	}
	t.Cleanup(func() { encodeGob = original })

	Save(filename)
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != previous {
		t.Fatalf("failed encode changed the GOB file: %q", data)
	}
}

func TestFailedWriteKeepsPreviousDBFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "db.gob")
	const previous = "previous database contents"
	if err := os.WriteFile(filename, []byte(previous), 0o600); err != nil {
		t.Fatal(err)
	}
	originalWrite := writeGobFile
	writeGobFile = func(string, []byte) error {
		return errors.New("disk full")
	}
	t.Cleanup(func() { writeGobFile = originalWrite })

	Save(filename)
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != previous {
		t.Fatalf("failed write changed the GOB file: %q", data)
	}
}

func TestSaveWritesSnapshotTakenBeforeLocksReleased(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "db.gob")
	ResetClients()
	t.Cleanup(ResetClients)
	first, err := NewClient("user", "before@example.com", crypt.Key("pw"), false)
	if err != nil {
		t.Fatal(err)
	}

	originalWrite := writeGobFile
	writeGobFile = func(name string, data []byte) error {
		if clientsMu.TryLock() {
			clientsMu.Unlock()
		} else {
			t.Error("disk write ran while the client lock was still held")
		}
		if _, err := NewClient("user", "after@example.com", crypt.Key("pw"), false); err != nil {
			t.Error(err)
		}
		return originalWrite(name, data)
	}
	t.Cleanup(func() { writeGobFile = originalWrite })

	Save(filename)
	store, err := saveload.LoadGob(filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, found := store.Clients[first.Id]; !found {
		t.Fatalf("saved snapshot is missing the original client: %+v", store.Clients)
	}
	for _, client := range store.Clients {
		if client.Email == "after@example.com" {
			t.Fatal("disk write encoded live state after the locks were released")
		}
	}
	if _, found := GetClientByEmail("after@example.com"); !found {
		t.Fatal("new client was not added during the disk write")
	}
}

func TestWaitForSaveWaitsForActiveSave(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "db.gob")
	started := make(chan struct{})
	release := make(chan struct{})
	original := writeGobFile
	writeGobFile = func(name string, data []byte) error {
		close(started)
		<-release
		return original(name, data)
	}
	t.Cleanup(func() { writeGobFile = original })

	saveDone := make(chan struct{})
	go func() {
		Save(filename)
		close(saveDone)
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("save never reached the file write")
	}

	waitDone := make(chan struct{})
	go func() {
		WaitForSave()
		close(waitDone)
	}()
	select {
	case <-waitDone:
		t.Fatal("WaitForSave returned while a save was still running")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	select {
	case <-saveDone:
	case <-time.After(5 * time.Second):
		t.Fatal("save did not finish")
	}
	select {
	case <-waitDone:
	case <-time.After(5 * time.Second):
		t.Fatal("WaitForSave did not return after the save finished")
	}
}

func allStateReadLocksHeld() bool {
	// A write-lock attempt can only succeed when no reader (including Save)
	// holds the collection lock.
	held := true
	if clientsMu.TryLock() {
		clientsMu.Unlock()
		held = false
	}
	if eventsMu.TryLock() {
		eventsMu.Unlock()
		held = false
	}
	if reservationsMu.TryLock() {
		reservationsMu.Unlock()
		held = false
	}
	return held
}
