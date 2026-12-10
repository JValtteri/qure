package middleware

import (
	"github.com/JValtteri/qure/server/internal/utils"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
)

type Request interface {
	UniversalRequest |
	EventRequest |
	LoginRequest |
	EventLogin	 |
	AuthenticateRequest |
	RegisterRequest |
	ReserveRequest |
	UserReservationsRequest |
	EventManipulationRequest |
	UserEventRequest |
	PasswordChangeRequest |
	EnhancedUserRequest |
	RoleChangeRequest |
	AdminReservationRequest
}

type EventRequest struct {
	EventID		crypt.ID
	SessionKey	crypt.Key
	Fingerprint	string
}

type LoginRequest struct {
	User		string
	Password	crypt.Key
	HashPrint	crypt.Hash
}

type EventLogin struct {
	EventID		crypt.Key
	HashPrint	crypt.Hash
}

type AuthenticateRequest struct {
	SessionKey	crypt.Key
	Fingerprint	string
}

type RegisterRequest struct {
	User		string
	Password	crypt.Key
	HashPrint	crypt.Hash
}

type ReserveRequest struct {
	Id			crypt.ID	// reservation ID for modifying event
	SessionKey	crypt.Key
	User		string
	Fingerprint	string
	HashPrint	crypt.Hash
	Size		int
	EventID		crypt.ID
	Timeslot	utils.Epoch
}

type UserReservationsRequest struct {
	SessionKey	crypt.Key
}

type EventManipulationRequest struct {
	SessionKey	crypt.Key
	Fingerprint	string
	Event		model.Event
}

type UserEventRequest struct {
	SessionKey	crypt.Key
}

type PasswordChangeRequest struct {
	User		string
	SessionKey	crypt.Key
	Fingerprint	string
	HashPrint	crypt.Hash
	Password	crypt.Key
	NewPassword	crypt.Key
}

type RoleChangeRequest struct {
	User		string
	Role		string
	SessionKey	crypt.Key
	Fingerprint	string
	HashPrint	crypt.Hash
	Password	crypt.Key
}

type EnhancedUserRequest struct {
	User		string
	SessionKey	crypt.Key
	Fingerprint	string
	HashPrint	crypt.Hash
	Password	crypt.Key
}

// AdminReservationRequest targets any reservation by ID. The owner is looked
// up by the server, so the request never carries the owner's email.
type AdminReservationRequest struct {
	Id			crypt.ID
	Size		int
	SessionKey	crypt.Key
	Fingerprint	string
}

type UniversalRequest struct {
	User			string
	Password		crypt.Key
	NewPassword		crypt.Key
	IsAdmin			bool
	EventID			crypt.ID
	Size			int
	Timeslot		utils.Epoch
	Event			model.Event
	Id				crypt.ID
	Role			string
	Fingerprint		string		// This is sensed by server
	HashPrint		crypt.Hash	// Hashed Fingerprint
	SessionKey		crypt.Key	// This comes from the cookie
}


type Identity interface {
	SessionKey()	crypt.Key
	Fingerprint()	string
}
