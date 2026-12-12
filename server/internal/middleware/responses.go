package middleware

import (
	"github.com/JValtteri/qure/server/internal/utils"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
)


type Response interface {
	RegistrationResponse |
	Authentication |
	EventManipulationResponse |
	model.Event |
	EventDetailResponse |
	StaffResponse |
	ReservationResponse |
	SuccessResponse |
	PasswordChangeResponse |
	[]model.Event |
	[]ReservationResponse |
	[]model.Client |
	ReservationEmailResponse |
	SystemSettingsResponse |
	PublicSettingsResponse
}

// SessionIssuer is a response that may carry a session key. The key is never
// encoded in the response body: the HTTP layer sets it as an HttpOnly cookie
// when it differs from the session the request came with.
type SessionIssuer interface {
	IssuedSession() crypt.Key
}

func (r RegistrationResponse) IssuedSession() crypt.Key   { return r.SessionKey }
func (r Authentication) IssuedSession() crypt.Key         { return r.SessionKey }
func (r PasswordChangeResponse) IssuedSession() crypt.Key { return r.SessionKey }
func (r ReservationResponse) IssuedSession() crypt.Key    { return r.Session }

// ReservationEmailResponse carries a reservation owner's email. It is sent
// only on an explicit, logged admin request.
type ReservationEmailResponse struct {
	Email		string
	Error		string
	ErrorCode	string				`json:",omitempty"` // errcode constant; see package errcode
}

// SystemSettingsResponse carries every system setting. Admin only.
type SystemSettingsResponse struct {
	RetentionSeconds			int
	TimeslotIncrementMinutes	int
	MaxSeatsPerUser				int
	Error						string
	ErrorCode					string				`json:",omitempty"` // errcode constant; see package errcode
	ErrorParams					map[string]string	`json:",omitempty"` // values for the translated message
}

// PublicSettingsResponse is the subset of the system settings anyone may read.
type PublicSettingsResponse struct {
	TimeslotIncrementMinutes	int
	MaxSeatsPerUser				int
}

type RegistrationResponse struct {
	SessionKey	crypt.Key			`json:"-"` // set as a cookie by the HTTP layer, never in the body
	Role		string
	Error		string
	ErrorCode	string				`json:",omitempty"` // errcode constant; see package errcode
	ErrorParams	map[string]string	`json:",omitempty"` // values for the translated message
}

type EventManipulationResponse struct {
	EventID	    crypt.ID
	Error		string
	ErrorCode	string				`json:",omitempty"` // errcode constant; see package errcode
	ErrorParams	map[string]string	`json:",omitempty"` // values for the translated message
}

type Authentication struct {
	User				string
	Authenticated		bool
	Role				string
	// The account fields below are sent only for a temporary (guest) account,
	// the kind an anonymous booking makes; a normal account omits them.
	IsTemporary			bool				`json:",omitempty"`
	ExpiresDt			utils.Epoch			`json:",omitempty"` // when the temporary account expires
	GeneratedPassword	bool				`json:",omitempty"` // it still has its generated password (the reservation ID)
	SessionKey			crypt.Key			`json:"-"` // set as a cookie by the HTTP layer, never in the body
	DeviceToken			string				`json:"-"` // trusted-device token; set as a cookie by the HTTP layer, never in the body
	Error				string
	ErrorCode			string				`json:",omitempty"` // errcode constant; see package errcode
	ErrorParams			map[string]string	`json:",omitempty"` // values for the translated message
}

type ReservationResponse struct {
	Id			crypt.ID
	EventID		crypt.ID
	ClientID	crypt.ID
	Size		int				// Party size
	Confirmed	int				// Reserved size
	Timeslot	utils.Epoch
	Expiration	utils.Epoch
	Error		string
	ErrorCode	string				`json:",omitempty"` // errcode constant; see package errcode
	ErrorParams	map[string]string	`json:",omitempty"` // values for the translated message
	Event 		Event
	Session		crypt.Key			`json:"-"` // set as a cookie by the HTTP layer, never in the body
}

// EventDetailResponse is one event plus whether the caller is signed up as
// staff for it. The event's fields are flattened into the JSON object.
type EventDetailResponse struct {
	model.Event
	StaffSignedUp	bool
}

type StaffResponse struct {
	Success			bool
	Staff			int				// Staff count after the request
	StaffSignedUp	bool
	Error			string
	ErrorCode		string				`json:",omitempty"` // errcode constant; see package errcode
	ErrorParams		map[string]string	`json:",omitempty"` // values for the translated message
}

type SuccessResponse struct {
	Success		bool
	Error		string
	ErrorCode	string				`json:",omitempty"` // errcode constant; see package errcode
	ErrorParams	map[string]string	`json:",omitempty"` // values for the translated message
}

type PasswordChangeResponse struct {
	Success		bool
	SessionKey	crypt.Key			`json:"-"` // set as a cookie by the HTTP layer, never in the body
	Error		string
	ErrorCode	string				`json:",omitempty"` // errcode constant; see package errcode
	ErrorParams	map[string]string	`json:",omitempty"` // values for the translated message
}


type Event struct {
	ID		crypt.ID
	Name	string
	DtStart	utils.Epoch
	DtEnd	utils.Epoch
}
