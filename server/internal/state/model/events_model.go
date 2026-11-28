package model

import (
	"slices"
	"sync"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

var Eventslock sync.RWMutex = sync.RWMutex{}

type Event struct {
	ID					crypt.ID
	Name				string
	ShortDescription	string
	LongDescription		string
	Draft				bool
	DtStart				utils.Epoch
	DtEnd				utils.Epoch
	StaffSlots			int
	Staff				int
	Timeslots			map[utils.Epoch]Timeslot
}


func addNElementsToList(number int, item crypt.ID, list []crypt.ID) []crypt.ID {
	items := slices.Repeat([]crypt.ID{item}, number)
	return append(list, items...)
}

func (e *Event) GetReservations() []crypt.ID {
	var reservationIDs = []crypt.ID{}
	for _, slot := range e.Timeslots {
		reservationIDs = append(reservationIDs, slot.Reservations...)
	}
	return reservationIDs
}

// Clone returns a deep copy of the event, including timeslot maps and slices.
func (e *Event) Clone() *Event {
	if e == nil {
		return nil
	}
	clone := *e
	if e.Timeslots != nil {
		clone.Timeslots = make(map[utils.Epoch]Timeslot, len(e.Timeslots))
		for k, slot := range e.Timeslots {
			slotCopy := slot
			if slot.Reservations != nil {
				slotCopy.Reservations = slices.Clone(slot.Reservations)
			}
			if slot.Queue != nil {
				slotCopy.Queue = slices.Clone(slot.Queue)
			}
			clone.Timeslots[k] = slotCopy
		}
	}
	return &clone
}
