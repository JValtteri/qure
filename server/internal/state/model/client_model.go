package model

import (
	"slices"

	"github.com/JValtteri/qure/server/internal/utils"
	"github.com/JValtteri/qure/server/internal/crypt"
)


type Client struct {
	Id				crypt.ID
	Password		crypt.Hash
	CreatedDt		utils.Epoch		// Unix timestamp
	ExpiresDt		utils.Epoch		// Unix timestamp, 0 = expire now, 0-- = keep indefinately
	IsTemporary		bool
	// PasswordChosen is set by any password change or admin reset. While it
	// is false, a temporary client still has its generated password (its
	// first reservation ID). Clients from older files decode as false.
	PasswordChosen	bool
	Email			string
	Phone			string
	Role			string
	Sessions		map[crypt.Key]Session
	Reservations	[]*Reservation
}

// Client is data only. Callers must use state to read or mutate shared data.

func (c *Client) GetPasswordHash() crypt.Hash {
	return c.Password
}

func (c *Client) GetEmail() string {
	return c.Email
}

func (c *Client) GetRole() string {
	return c.Role
}

func (c *Client) IsAdmin() bool {
	return c.Role == "admin"
}

func (c *Client) IsStaff() bool {
	return slices.Contains([]string{"staff", "admin"}, c.Role)
}

func (c *Client) GetReservations() []*Reservation {
	return c.Reservations
}

// Clone returns a copy of the client with mutable fields copied, including
// each reservation and its event. Callers cannot reach stored event timeslots
// through the returned client.
func (c *Client) Clone() *Client {
	if c == nil {
		return nil
	}
	clone := *c
	if c.Sessions != nil {
		clone.Sessions = make(map[crypt.Key]Session, len(c.Sessions))
		for k, v := range c.Sessions {
			clone.Sessions[k] = v
		}
	}
	if c.Reservations != nil {
		clone.Reservations = make([]*Reservation, len(c.Reservations))
		for i, res := range c.Reservations {
			if res == nil {
				continue
			}
			resCopy := *res
			if res.Event != nil {
				resCopy.Event = res.Event.Clone()
			}
			clone.Reservations[i] = &resCopy
		}
	}
	return &clone
}
