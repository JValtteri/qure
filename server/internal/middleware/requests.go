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
	ConvertAccountRequest |
	EnhancedUserRequest |
	RoleChangeRequest |
	AdminReservationRequest |
	SettingsUpdateRequest
}

type EventRequest struct {
	EventID		crypt.ID
	SessionKey	crypt.Key
	Fingerprint	string
}

type LoginRequest struct {
	User		string
	Password	crypt.Key
	Fingerprint	string
}

type EventLogin struct {
	EventID		crypt.Key
}

type AuthenticateRequest struct {
	SessionKey	crypt.Key
	Fingerprint	string
}

type RegisterRequest struct {
	User		string
	Password	crypt.Key
	Fingerprint	string
}

type ReserveRequest struct {
	Id			crypt.ID	// reservation ID for modifying event
	SessionKey	crypt.Key
	User		string
	Fingerprint	string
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
	Password	crypt.Key
	NewPassword	crypt.Key
}

// ConvertAccountRequest makes the session's temporary account permanent.
// NewPassword is required only while the account has its generated password.
type ConvertAccountRequest struct {
	User		string
	SessionKey	crypt.Key
	Fingerprint	string
	NewPassword	crypt.Key
}

type RoleChangeRequest struct {
	User		string
	Role		string
	SessionKey	crypt.Key
	Fingerprint	string
	Password	crypt.Key
}

type EnhancedUserRequest struct {
	User		string
	SessionKey	crypt.Key
	Fingerprint	string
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

// SettingsUpdateRequest replaces the system settings. Admin only.
type SettingsUpdateRequest struct {
	SessionKey					crypt.Key
	Fingerprint					string
	TimeslotIncrementMinutes	int
	RetentionSeconds			*int		// Absent keeps the stored value
	MaxSeatsPerUser				*int		// Absent keeps the stored value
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
	Fingerprint		string		// This is sensed by server. It is hashed only where it is stored
	SessionKey		crypt.Key	// This comes from the cookie

	// System settings
	TimeslotIncrementMinutes	int
	RetentionSeconds			*int
	MaxSeatsPerUser				*int
}


type Identity interface {
	SessionKey()	crypt.Key
	Fingerprint()	string
}
