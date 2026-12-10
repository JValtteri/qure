package model

import (
	"slices"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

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
	// StaffMembers holds the client IDs of staff signed up for the event.
	// Staff always equals its length. It is persisted but never sent to or
	// read from clients.
	StaffMembers		[]crypt.ID	`json:"-"`
}


func addNElementsToList(number int, item crypt.ID, list []crypt.ID) []crypt.ID {
	items := slices.Repeat([]crypt.ID{item}, number)
	return append(list, items...)
}

// HasStaffMember reports whether the client is signed up as staff.
func (e *Event) HasStaffMember(clientID crypt.ID) bool {
	return slices.Contains(e.StaffMembers, clientID)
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
	if e.StaffMembers != nil {
		clone.StaffMembers = slices.Clone(e.StaffMembers)
	}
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
