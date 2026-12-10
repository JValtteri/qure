package model

import (
	"fmt"

	"github.com/JValtteri/qure/server/internal/utils"
	"github.com/JValtteri/qure/server/internal/crypt"
)

type Clients struct {
	ByID		map[crypt.ID]*Client		// by client ID
	BySession	map[crypt.Key]*Client		// by session key
	ByEmail		map[string]*Client			// by email
}

// AddReservationLocked appends a reservation to a client. The caller must
// hold the client lock; this method takes no locks.
func (c *Clients) AddReservationLocked(id crypt.ID, reservation *Reservation) error {
	client, ok := c.ByID[id]
	if !ok {
		return fmt.Errorf("no client found with ID <%v>", id)
	}
	client.Reservations = append(client.Reservations, reservation)
	return nil
}

// RemoveReservationLocked drops a reservation from a client. The caller must
// hold the client lock; this method takes no locks.
func (c *Clients) RemoveReservationLocked(id crypt.ID, reservation *Reservation) error {
	client, ok := c.ByID[id]
	if !ok {
		return fmt.Errorf("no client found with ID <%v>", id)
	}
	filtered := make([]*Reservation, 0, len(client.Reservations))
	for _, value := range client.Reservations {
		if value != nil && reservation != nil && value.Id == reservation.Id {
			continue
		}
		filtered = append(filtered, value)
	}
	client.Reservations = filtered
	return nil
}


// CreateClient builds a client around an already hashed password, so the slow
// hash can be made before any state lock is taken.
func CreateClient(idBytes crypt.ID, expire utils.Epoch, email string, passwordHash crypt.Hash, role string) *Client {
	return &Client{
		Id:			crypt.ID(idBytes),
		Password:	passwordHash,
		CreatedDt:	utils.EpochNow(),
		ExpiresDt:	expire,
		Email:		email,
		Phone:		"",
		Role:		role,
		Sessions:	make(map[crypt.Key]Session),
	}
}
