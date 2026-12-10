package middleware

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state"
	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state/model"
)


// Login with a regular account.
//
// An unknown email and a wrong password return the same empty
// Authentication. An unknown email is compared against a dummy hash, so it
// costs the same Argon2id work as a known one. A throttled attempt is refused
// before any comparison, even with the right password, with
// errcode.TooManyAttempts and the seconds until the next attempt; the
// throttle counts emails as typed, so a throttled unknown email gets the same
// reply as a known one. When every Argon2id slot is taken, known and unknown
// emails alike get the same busy response, which does not count as a failed
// attempt.
func Login(rq LoginRequest) (Authentication) {
    limiter := loginThrottle.Load()
    if retryAfter, ok := limiter.Reserve(rq.User); !ok {
        log.Printf("Login for '%v' refused: too many failed attempts\n", rq.User)
        return tooManyAttemptsAuthentication(retryAfter)
    }
    auth := checkLogin(rq)
    // Settle the attempt Allow reserved: only a wrong password (or unknown
    // email) counts as a failure; busy and server errors release it.
    switch {
    case auth.Authenticated:
        limiter.Success(rq.User)
    case auth.ErrorCode == "":
        limiter.Failure(rq.User)
    default:
        limiter.Abandon(rq.User)
    }
    return auth
}

// tooManyAttemptsAuthentication is the reply to a login the throttle
// refused, with the wait rounded up to whole seconds.
func tooManyAttemptsAuthentication(retryAfter time.Duration) Authentication {
    seconds := int64((retryAfter + time.Second - 1) / time.Second)
    return Authentication{
        Error:       "Too many login attempts, try again later",
        ErrorCode:   errcode.TooManyAttempts,
        ErrorParams: map[string]string{"seconds": strconv.FormatInt(seconds, 10)},
    }
}

// checkLogin checks the credentials of an attempt the throttle allowed.
func checkLogin(rq LoginRequest) Authentication {
    client, found := state.GetClientByEmail(rq.User)
    if !found {
        if err := crypt.CompareToDummyHash(rq.Password); err != nil {
            return busyAuthentication()
        }
        return Authentication{}
    }
    return checkPasswordAuthentication(client, rq.Password, crypt.HashFingerprint(rq.Fingerprint))
}

// Login using a reservation made without an account
// This feature has been removed as redundant
// func ReservationLogin(rq EventLogin) Authentication

func Logout(rq AuthenticateRequest) Authentication {
	auth := Authentication{}
	err := state.RemoveSession(rq.SessionKey)
	if err != nil {
		auth.Error = fmt.Sprintf("%v", err)
		auth.ErrorCode = errcode.SessionInvalid
	}
	return auth
}

func AuthenticateSession(rq AuthenticateRequest) Authentication {
    auth := Authentication{}
    client, err := state.ResumeSession(rq.SessionKey, rq.Fingerprint)
    if err != nil {
        return auth
    }
	populateAuthObject(&auth, true, client.Role)
    auth.SessionKey = rq.SessionKey
    auth.User = client.Email
    return auth
}

func Register(rq RegisterRequest) RegistrationResponse {
    role := "guest"
    if len(rq.User) < c.GetConfig().MIN_USERNAME_LENGTH {
        return RegistrationResponse{
            Error: fmt.Sprintf("Username length must be at least %v characters", c.GetConfig().MIN_USERNAME_LENGTH),
            ErrorCode: errcode.UsernameTooShort,
            ErrorParams: minLengthParams(c.GetConfig().MIN_USERNAME_LENGTH),
        }
    }
    if len(rq.Password) < c.GetConfig().MIN_PASSWORD_LENGTH {
        return RegistrationResponse{
            Error: fmt.Sprintf("Password length must be at least %v characters", c.GetConfig().MIN_PASSWORD_LENGTH),
            ErrorCode: errcode.PasswordTooShort,
            ErrorParams: minLengthParams(c.GetConfig().MIN_PASSWORD_LENGTH),
        }
    }
    _, key, err := state.NewClientWithSession(role, rq.User, rq.Password, crypt.HashFingerprint(rq.Fingerprint))
    if errors.Is(err, crypt.ErrBusy) {
        return busyRegistrationResponse()
    }
    if err != nil {
        // A taken email gets the same answer as any other failure, so the
        // response doesn't confirm that an account exists.
        log.Printf("Registration failed: %v\n", err)
        return RegistrationResponse{
            Error: "Couldn't create the account",
            ErrorCode: errcode.RegistrationFailed,
        }
    }
	return RegistrationResponse{SessionKey: key, Role: role}
}

func MakeReservation(rq ReserveRequest) ReservationResponse {
	res := state.MakeReservation(
		rq.SessionKey,	rq.User,	rq.Fingerprint,	crypt.HashFingerprint(rq.Fingerprint),
		rq.Size,		rq.EventID,	rq.Timeslot,	rq.Id,
	)
	return reservationViewToResponse(res)	// The state call returns a small reservation view
}

func CancelReservation(rq ReserveRequest) ReservationResponse {
	res := state.CancelReservation(rq.SessionKey, rq.Fingerprint, rq.EventID, rq.Timeslot, rq.Id)
	return reservationViewToResponse(res)	// The state call returns a small reservation view
}

func ChangePassword(rq PasswordChangeRequest) PasswordChangeResponse {
	if len(rq.NewPassword) < c.GetConfig().MIN_PASSWORD_LENGTH {
		return PasswordChangeResponse{
			Error: fmt.Sprintf("Password length must be at least %v characters", c.GetConfig().MIN_PASSWORD_LENGTH),
			ErrorCode: errcode.PasswordTooShort,
			ErrorParams: minLengthParams(c.GetConfig().MIN_PASSWORD_LENGTH),
		}
	}
	var failure = PasswordChangeResponse{
		Success: false,
		Error: "Authentication failed",
		ErrorCode: errcode.AuthFailed,
	}
	key, err := state.ChangePasswordAndRotate(
		rq.User,
		rq.SessionKey,
		rq.Fingerprint,
		crypt.HashFingerprint(rq.Fingerprint),
		rq.Password,
		rq.NewPassword,
	)
	if errors.Is(err, crypt.ErrBusy) {
		return busyPasswordChangeResponse()
	}
	if errors.Is(err, state.ErrClientNotFound) {
		log.Printf("Attempted change password on non-existant user '%v'\n", rq.User)
		return failure
	}
	if err != nil {
		return failure
	}
	return PasswordChangeResponse{ Success: true, SessionKey: key }
}

func RemoveUser(rq EnhancedUserRequest) SuccessResponse {
	var failure = SuccessResponse{
		Success: false,
		Error: "Authentication failed",
		ErrorCode: errcode.AuthFailed,
	}
	err := state.RemoveClientWithCredentials(state.Credentials{
		User:        rq.User,
		SessionKey:  rq.SessionKey,
		Fingerprint: rq.Fingerprint,
		Password:    rq.Password,
	})
	if errors.Is(err, crypt.ErrBusy) {
		return busySuccessResponse()
	}
	// Every failure, an unknown user included, gets the same answer, so the
	// response neither echoes the user nor says whether it exists.
	if err != nil {
		return failure
	}
	return SuccessResponse{
		Success: true,
	}
}

func checkPasswordAuthentication(
	client *model.Client,  password crypt.Key,  hashedFingerprint crypt.FingerprintHash,
) Authentication {
    verified, key, err := state.VerifyPasswordAndAddSession(client.Id, password, hashedFingerprint)
    if errors.Is(err, state.ErrAuthentication) {
        log.Printf("Client '%v's' password didn't match\n", client.Email)
        return Authentication{}
    }
    if errors.Is(err, crypt.ErrBusy) {
        return busyAuthentication()
    }
    if err != nil {
        return Authentication{Error: fmt.Sprintf("%v", err), ErrorCode: errcode.ServerError}
    }
    auth := Authentication{}
	populateAuthObject(&auth, true, verified.Role)
    auth.User = verified.Email
    auth.SessionKey = key
    return auth
}

func populateAuthObject(auth *Authentication, authorized bool, role string) {
    auth.Authenticated = authorized
	auth.Role = role
}

// busyMessage is the Error text sent with errcode.ServerBusy.
const busyMessage = "Server busy, try again shortly"

// The busy* helpers build the errcode.ServerBusy response for each response
// shape, for when an Argon2id operation returned crypt.ErrBusy.

func busyAuthentication() Authentication {
    return Authentication{Error: busyMessage, ErrorCode: errcode.ServerBusy}
}

func busyRegistrationResponse() RegistrationResponse {
    return RegistrationResponse{Error: busyMessage, ErrorCode: errcode.ServerBusy}
}

func busyPasswordChangeResponse() PasswordChangeResponse {
    return PasswordChangeResponse{Error: busyMessage, ErrorCode: errcode.ServerBusy}
}

func busySuccessResponse() SuccessResponse {
    return SuccessResponse{Success: false, Error: busyMessage, ErrorCode: errcode.ServerBusy}
}

// minLengthParams carries a minimum length for the client's translated message.
func minLengthParams(min int) map[string]string {
	return map[string]string{"min": strconv.Itoa(min)}
}
