package saveload

import (
	"encoding/gob"
	"io"
	"os"
	"path/filepath"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
)

type PersistedStore struct {
	Clients				map[crypt.ID]*model.Client			// clients.byID
	Events				map[crypt.ID]model.Event			// events
	Reservations		map[crypt.ID]model.Reservation		// reservations.byID
	FingerprintSecret	[]byte								// Keys fingerprint hashes. Empty in files saved before it was persisted
	Settings			*model.SystemSettings				// Runtime system settings. Nil in files saved before they were persisted
}

// EncodeGob writes one snapshot into w. It is not thread-safe and takes no
// locks: the state package must hold every collection lock for the duration of
// this call so the maps and the values they point to cannot change mid-encode.
func EncodeGob(
	w io.Writer,
	clients map[crypt.ID]*model.Client,
	events map[crypt.ID]model.Event,
	reservations map[crypt.ID]model.Reservation,
	fingerprintSecret []byte,
	settings *model.SystemSettings,
) error {
	store := PersistedStore{
		Clients:			clients,
		Events:				events,
		Reservations:		reservations,
		FingerprintSecret:	fingerprintSecret,
		Settings:			settings,
	}
	return gob.NewEncoder(w).Encode(store)
}

// WriteGobFile installs a complete GOB snapshot at filename through a temp
// file in the same directory and an atomic rename. A failed write or rename
// removes the temp file and leaves any previous DB file untouched.
func WriteGobFile(filename string, data []byte) error {
	tempFile, err := os.CreateTemp(filepath.Dir(filename), "."+filepath.Base(filename)+".tmp-")
	if err != nil {
		return err
	}
	tempName := tempFile.Name()
	if _, err := tempFile.Write(data); err != nil {
		tempFile.Close()
		os.Remove(tempName)
		return err
	}
	if err := tempFile.Sync(); err != nil {
		tempFile.Close()
		os.Remove(tempName)
		return err
	}
	if err := tempFile.Close(); err != nil {
		os.Remove(tempName)
		return err
	}
	if err := os.Rename(tempName, filename); err != nil {
		os.Remove(tempName)
		return err
	}
	return nil
}

func LoadGob(filename string) (PersistedStore, error) {
	var store PersistedStore
	file, err := os.Open(filename)
	if err != nil {
		return store, err
	}
	defer file.Close()
	if err := gob.NewDecoder(file).Decode(&store); err != nil {
		return store, err
	}
	return store, nil
}

func init() {
	// Registers every concrete type that appears in the graph.
	// gob must know the type to serialize a pointer.
	gob.Register(&model.Client{})
	gob.Register(&model.Session{})
	gob.Register(&model.Event{})
	gob.Register(&model.Timeslot{})
	gob.Register(&model.Reservation{})
}
