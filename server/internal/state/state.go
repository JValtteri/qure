package state

import (
	"github.com/JValtteri/qure/server/internal/crypt"
	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/state/model"
)


var clients model.Clients = model.Clients{
	ByID:		make(map[crypt.ID]*model.Client),
	BySession:	make(map[crypt.Key]*model.Client),
	ByEmail:	make(map[string]*model.Client),
}

var events map[crypt.ID]model.Event = make(map[crypt.ID]model.Event)

var reservations model.Reservations = model.Reservations{
	ByID:		make(map[crypt.ID]model.Reservation),
	ByEmail:	make(map[string]*model.Reservation),
}


func Initialize() {
	ResetSettings()							// Seeds the defaults from the loaded config for a first boot
	Load(c.GetConfig().DB_FILE_NAME)		// Resumes previously saved state
}

// ResetClients is a startup/test operation, not a request path.
func ResetClients() {
	unlock := lockClientsWrite()
	defer unlock()
	clients = model.Clients{
		ByID:		make(map[crypt.ID]*model.Client),
		BySession:	make(map[crypt.Key]*model.Client),
		ByEmail:	make(map[string]*model.Client),
	}
}

// ResetEvents is a startup/test operation, not a request path.
func ResetEvents() {
	eventsMu.Lock()
	defer eventsMu.Unlock()
	events = make(map[crypt.ID]model.Event)
}

// ResetReservations is a startup/test operation, not a request path.
func ResetReservations() {
	reservationsMu.Lock()
	defer reservationsMu.Unlock()
	reservations = model.Reservations{
		ByID:		make(map[crypt.ID]model.Reservation),
		ByEmail:	make(map[string]*model.Reservation),
	}
}
