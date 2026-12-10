// Package errcode lists the stable error codes sent to clients in the
// ErrorCode field, next to the human-readable Error text.
//
// Clients translate the code (and any ErrorParams) for the user; the Error
// text is English, may carry internal detail and is meant for logs. A code is
// part of the API contract: rename one only together with the client.
package errcode

const (
	// InvalidRequest: the request body failed decoding or validation (HTTP 400).
	InvalidRequest = "invalid_request"
	// AuthFailed: wrong password, or a session without the needed rights.
	AuthFailed = "auth_failed"
	// SessionInvalid: the session is missing, expired or doesn't match.
	SessionInvalid = "session_invalid"
	// UserNotFound: the target account doesn't exist.
	UserNotFound = "user_not_found"
	// UsernameTooShort: ErrorParams["min"] holds the minimum length.
	UsernameTooShort = "username_too_short"
	// PasswordTooShort: ErrorParams["min"] holds the minimum length.
	PasswordTooShort = "password_too_short"
	// EmailTaken: an account with this email already exists.
	EmailTaken = "email_taken"
	// EventNotFound: the event doesn't exist.
	EventNotFound = "event_not_found"
	// ReservationNotFound: the reservation ID is missing or unknown.
	ReservationNotFound = "reservation_not_found"
	// InvalidSize: the group size isn't allowed for this action.
	InvalidSize = "invalid_size"
	// NoChange: an amend request didn't change the reservation.
	NoChange = "no_change"
	// ReservationFailed: the reservation couldn't be made or changed.
	ReservationFailed = "reservation_failed"
	// StaffFull: every staff slot of the event is taken.
	StaffFull = "staff_full"
	// ServerError: an internal failure the user can only retry.
	ServerError = "server_error"
)
