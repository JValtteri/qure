package state

import (
	"bytes"
	"io"
	"log"
	"sync"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/saveload"
	"github.com/JValtteri/qure/server/internal/state/model"
)

type gobEncoder func(
	io.Writer,
	map[crypt.ID]*model.Client,
	map[crypt.ID]model.Event,
	map[crypt.ID]model.Reservation,
	[]byte,
	*model.SystemSettings,
) error

type gobFileWriter func(string, []byte) error

// The storage seam is replaceable here: state callers only ever call Save.
var (
	encodeGob    gobEncoder    = saveload.EncodeGob
	writeGobFile gobFileWriter = saveload.WriteGobFile
)

// saveMu is held for a whole save. TryLock makes a second concurrent save a
// no-op; SaveAndWait and WaitForSave lock it to wait for a save in progress.
var saveMu sync.Mutex

// Save writes one consistent snapshot to filename. A save that is already
// running makes this call return at once without touching the GOB file.
// Use it where a later save will catch up, such as the janitor.
func Save(filename string) {
	if !saveMu.TryLock() {
		return
	}
	defer saveMu.Unlock()
	saveLocked(filename)
}

// SaveAndWait writes a snapshot even when another save is running: it waits
// for that save to finish, then saves again. A running save may have read
// the state before the caller's change, so a change that must survive a
// crash, such as a settings update, is saved with this.
func SaveAndWait(filename string) {
	saveMu.Lock()
	defer saveMu.Unlock()
	saveLocked(filename)
}

// saveLocked encodes and writes one snapshot. The caller holds saveMu.
func saveLocked(filename string) {
	var buffer bytes.Buffer
	// Save owns the locks: encoding reads live state, then the locks are
	// released before the buffer is written to disk.
	var encodeErr error
	func() {
		unlock := lockAllStateRead()
		defer unlock()
		current := GetSettings()
		encodeErr = encodeGob(&buffer, clients.ByID, events, reservations.ByID, crypt.FingerprintSecret(), &current)
	}()
	if encodeErr != nil {
		log.Printf("save: encoding snapshot: %v", encodeErr)
		return
	}
	if err := writeGobFile(filename, buffer.Bytes()); err != nil {
		log.Printf("save: writing GOB file: %v", err)
	}
}

// WaitForSave blocks until any in-progress save has finished. It replaces the
// WaitGroup handshake at shutdown, which could race with Save's Add call.
func WaitForSave() {
	saveMu.Lock()
	saveMu.Unlock()
}

func Load(filename string) {
	unlock := lockAllStateWrite()
	defer unlock()
	store, err := saveload.LoadGob(filename)
	if err != nil {
		log.Println(err)
	} else {
		clients.ByID = store.Clients
		events = store.Events
		reservations.ByID = store.Reservations
		// A file saved before the secret was persisted has none: keep the
		// current one. Sessions from that file hold legacy fingerprint
		// hashes, which are re-stored with this secret on their next use.
		if len(store.FingerprintSecret) > 0 {
			crypt.SetFingerprintSecret(store.FingerprintSecret)
		}
		// A file saved before settings were persisted has none: seed the
		// defaults. Once stored, the saved settings win over the defaults.
		if store.Settings != nil {
			UpdateSettings(*store.Settings)
		} else {
			UpdateSettings(defaultSettings())
		}
		rebuildIndexes()
	}
}

func rebuildIndexes() {
	log.Println("Re-indexing state data...")
	// Always rebuild derived indexes from the loaded records so entries for a
	// removed client or reservation cannot survive a reload.
	clients.BySession = make(map[crypt.Key]*model.Client)
	clients.ByEmail = make(map[string]*model.Client)
	reservations.ByEmail = make(map[string]*model.Reservation)
	restoreClients()      // Clients: bySession, byEmail
	reIndexReservations() // Reservations: byEmail
}

func restoreClients() {
	for _, client := range clients.ByID {
		reIndexClientByEmail(client)
		reIndexClientBySession(client)
	}
}

func reIndexReservations() {
	var invalidReservations []crypt.ID
	for id, reservation := range reservations.ByID {
		// This shouldn't be needed, but if the data becomes desynced, this
		// prevents saveload from crashing and cleans up the worst offenders.
		// A malformed record must not stop the rest of the index rebuild.
		if reservation.Client == "" || clients.ByID[reservation.Client] == nil {
			invalidReservations = append(invalidReservations, id)
			removeInvalidReservationFromEvent(reservation)
			continue
		}
		clientEmail := clients.ByID[reservation.Client].Email
		indexed := reservation
		reservations.ByEmail[clientEmail] = &indexed
	}
	// If any dangling reservations are encountered, they are removed
	for _, invalidReservationID := range invalidReservations {
		log.Println(invalidReservationID)
		delete(reservations.ByID, invalidReservationID)
	}
}

// This shouldn't be needed, but if the data becomes desynced,
// this is used to clean dangling reservations. The canonical event is read from
// the events map because a decoded reservation may hold its own event copy.
func removeInvalidReservationFromEvent(reservation model.Reservation) {
	if reservation.Event == nil {
		return
	}
	event, found := events[reservation.Event.ID]
	if !found {
		return
	}
	timeslot, found := event.Timeslots[reservation.Timeslot]
	if !found {
		return
	}
	timeslot.Reservations = model.FilterFrom(timeslot.Reservations, reservation.Id)
	timeslot.Queue = model.FilterFrom(timeslot.Queue, reservation.Id)
	timeslot.Reserved = len(timeslot.Reservations)
	event.Timeslots[reservation.Timeslot] = timeslot
	events[event.ID] = event
}

func reIndexClientBySession(client *model.Client) {
	for sessionKey := range client.Sessions {
		clients.BySession[sessionKey] = client
	}
}

func reIndexClientByEmail(client *model.Client) {
	clients.ByEmail[client.Email] = client
}
