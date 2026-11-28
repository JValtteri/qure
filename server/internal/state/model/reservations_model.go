package model

import (
	"github.com/JValtteri/qure/server/internal/crypt"
)

type Reservations struct {
	ByID    map[crypt.ID]Reservation
	ByEmail map[string]*Reservation
}

// UpdateLocked updates reservations.ByID, reservations.ByEmail and the
// owning client's reservation list. The caller must hold the reservation and
// client locks (and the event lock when the event is being changed), in that
// order. This method takes no locks.
func (r *Reservations) UpdateLocked(res Reservation, clients *Clients) error {
	if res.Size > 0 {
		r.ByID[res.Id] = res
		clientEmail := clients.ByID[res.Client].Email
		r.ByEmail[clientEmail] = &res
		if err := clients.RemoveReservationLocked(res.Client, &res) ; err != nil {
			return err
		}
		return clients.AddReservationLocked(res.Client, &res)
	} else {
		clientEmail := clients.ByID[res.Client].Email
		delete(r.ByID, res.Id)
		delete(r.ByEmail, clientEmail)
		return clients.RemoveReservationLocked(res.Client, &res)
	}
}
