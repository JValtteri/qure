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
) error

type gobFileWriter func(string, []byte) error

// The storage seam is replaceable here: state callers only ever call Save.
var (
	encodeGob    gobEncoder    = saveload.EncodeGob
	writeGobFile gobFileWriter = saveload.WriteGobFile
)

// saveMu is held for a whole save. TryLock makes a second concurrent save a
// no-op; WaitForSave can lock it to wait for an in-progress save at shutdown.
var saveMu sync.Mutex

// Save writes one consistent snapshot to filename. A save that is already
// running makes this call return at once without touching the GOB file.
func Save(filename string) {
	if !saveMu.TryLock() {
		return
	}
	defer saveMu.Unlock()

	var buffer bytes.Buffer
	if err := encodeSnapshot(&buffer); err != nil {
		log.Printf("save: encoding snapshot: %v", err)
		return
	}
	if err := writeGobFile(filename, buffer.Bytes()); err != nil {
		log.Printf("save: writing GOB file: %v", err)
	}
}

// encodeSnapshot holds every state lock while the encoder reads live state.
// Once the locks are released the caller only has the buffer, never live data.
func encodeSnapshot(buffer *bytes.Buffer) error {
	unlock := lockAllStateRead()
	defer unlock()
	return encodeGob(buffer, clients.ByID, events, reservations.ByID)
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
		clients.ByID		= store.Clients
		events				= store.Events
		reservations.ByID	= store.Reservations
		rebuildIndexes()
	}
}

func rebuildIndexes() {
	log.Println("Re-indexing state data...")
	restoreClients()								// Clients: bySession, byEmail
	reIndexReservations()							// Reservations: byEmail
}

func restoreClients() {
	for _, client := range clients.ByID {
		reIndexClientByEmail(client)
		reIndexClientBySession(client)
	}
}

func reIndexReservations() {
	var invalidReservations []crypt.ID
	for _, reservation := range reservations.ByID {
		if reservation.Client == "" {
			break
		}
		// This shouldn't be needed, but if the data becomes desynced, this
		// prevents saveload from crashing and cleans up the worst offenders
		if clients.ByID[reservation.Client] == nil {
			invalidReservations = append(invalidReservations, reservation.Id)
			if reservation.Event != nil {
				removeInvalidReservationFromEvent(reservation)
			}
			continue
		}
		clientEmail := clients.ByID[reservation.Client].Email
		reservations.ByEmail[clientEmail] = &reservation
	}
	// If any dangling reservations are encountered, they are removed
	for _, invalidReservationID := range invalidReservations {
		log.Println(invalidReservationID)
		delete(reservations.ByID, invalidReservationID)
	}
}

// This shouldn't be needed, but if the data becomes desynced,
// this is used to clean dangling reservations
func removeInvalidReservationFromEvent(reservation model.Reservation) {
	var timeslot = reservation.Event.Timeslots[reservation.Timeslot]
	var eventReservations = timeslot.Reservations
	var eventQueue = timeslot.Queue
	// remove invalid from Reservations and Queue
	eventReservations	= model.FilterFrom(eventReservations, reservation.Id)
	eventQueue			= model.FilterFrom(eventQueue, reservation.Id)
	// Substitute back modified lists
	timeslot.Reservations	= eventReservations
	timeslot.Queue 			= eventQueue
	timeslot.Reserved = len(eventReservations)
	reservation.Event.Timeslots[reservation.Timeslot] = timeslot
}

func reIndexClientBySession(client *model.Client) {
	for sessionKey := range client.Sessions {
		clients.BySession[sessionKey] = client
	}
}

func reIndexClientByEmail(client *model.Client) {
	clients.ByEmail[client.Email] = client
}
