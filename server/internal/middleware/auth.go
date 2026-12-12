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
	"github.com/JValtteri/qure/server/internal/trusteddevice"
)


// LoginWithDevice logs in with a regular account. deviceToken is the
// trusted-device token the browser sent, if any.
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
//
// A valid, unexpired device token for the account being logged into moves
// the attempt from the account's throttle to the token's own: a lockout or a
// full table caused by guesses from elsewhere doesn't refuse it, and its
// failures don't count against the account. If the per-device table is full
// and can't track the token, the login is treated as if no token was sent,
// so a table filled by someone else never refuses a login on its own. Any
// other token is ignored. A successful login returns a fresh token in
// DeviceToken.
func LoginWithDevice(rq LoginRequest, deviceToken string) Authentication {
    client, found := state.GetClientByEmail(rq.User)
    devices := trustedDevices.Load()
    limiter, key, logSuffix := loginThrottle.Load(), rq.User, ""
    var retryAfter time.Duration
    reserved, tracked := false, false
    if found {
        device, ok := trusteddevice.Verify(
            deviceToken, client.Id, string(client.Password), devices.now(), devices.maxAge,
        )
        if ok {
            retryAfter, reserved, tracked = devices.throttle.ReserveTracked(device)
            if tracked {
                limiter, key, logSuffix = devices.throttle, device, " from a trusted device"
            }
        }
    }
    if !tracked {
        // No usable token, or the device table is full: throttle the
        // account, as if no token had been sent.
        retryAfter, reserved = limiter.Reserve(key)
    }
    if !reserved {
        log.Printf("Login for '%v'%v refused: too many failed attempts\n", rq.User, logSuffix)
        return tooManyAttemptsAuthentication(retryAfter)
    }
    auth := checkLogin(client, found, rq, devices)
    // Settle the attempt Reserve made: only a wrong password (or unknown
    // email) counts as a failure; busy and server errors release it.
    switch {
    case auth.Authenticated:
        limiter.Success(key)
    case auth.ErrorCode == "":
        limiter.Failure(key)
    default:
        limiter.Abandon(key)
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
// client and found are the account looked up by the request's email.
func checkLogin(client *model.Client, found bool, rq LoginRequest, devices *trustedDeviceSettings) Authentication {
    if !found {
        if err := crypt.CompareToDummyHash(rq.Password); err != nil {
            return busyAuthentication()
        }
        return Authentication{}
    }
    auth, verified := checkPasswordAuthentication(client, rq.Password, crypt.HashFingerprint(rq.Fingerprint))
    if auth.Authenticated {
        auth.DeviceToken = issueDeviceToken(verified, devices)
    }
    return auth
}

// issueDeviceToken returns a new trusted-device token for client, bound to
// its current password hash, or "" if one could not be made.
func issueDeviceToken(client *model.Client, devices *trustedDeviceSettings) string {
    token, err := trusteddevice.Issue(client.Id, string(client.Password), devices.now())
    if err != nil {
        log.Printf("Error issuing a trusted-device token: %v\n", err)
        return ""
    }
    return token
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
	populateAuthObject(&auth, true, client)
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

// ConvertAccount makes the session's temporary account a normal account that
// never expires. While the account has its generated password, a new password
// of at least MIN_PASSWORD_LENGTH is required and set in the same
// transaction, and the session is rotated as in a password change.
func ConvertAccount(rq ConvertAccountRequest) PasswordChangeResponse {
	tooShort := PasswordChangeResponse{
		Error: fmt.Sprintf("Password length must be at least %v characters", c.GetConfig().MIN_PASSWORD_LENGTH),
		ErrorCode: errcode.PasswordTooShort,
		ErrorParams: minLengthParams(c.GetConfig().MIN_PASSWORD_LENGTH),
	}
	if rq.NewPassword != "" && len(rq.NewPassword) < c.GetConfig().MIN_PASSWORD_LENGTH {
		return tooShort
	}
	key, err := state.ConvertTemporaryClient(
		rq.User,
		rq.SessionKey,
		rq.Fingerprint,
		crypt.HashFingerprint(rq.Fingerprint),
		rq.NewPassword,
	)
	switch {
	case err == nil:
		return PasswordChangeResponse{ Success: true, SessionKey: key }
	case errors.Is(err, crypt.ErrBusy):
		return busyPasswordChangeResponse()
	case errors.Is(err, state.ErrPasswordRequired):
		return tooShort
	case errors.Is(err, state.ErrNotTemporary):
		return PasswordChangeResponse{ Error: "The account is not temporary", ErrorCode: errcode.NotTemporary }
	default:
		return PasswordChangeResponse{ Error: "Authentication failed", ErrorCode: errcode.AuthFailed }
	}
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

// checkPasswordAuthentication checks the password and opens a session. On
// success it also returns the client as verified, with the password hash the
// session was opened under.
func checkPasswordAuthentication(
	client *model.Client,  password crypt.Key,  hashedFingerprint crypt.FingerprintHash,
) (Authentication, *model.Client) {
    verified, key, err := state.VerifyPasswordAndAddSession(client.Id, password, hashedFingerprint)
    if errors.Is(err, state.ErrAuthentication) {
        log.Printf("Client '%v's' password didn't match\n", client.Email)
        return Authentication{}, nil
    }
    if errors.Is(err, crypt.ErrBusy) {
        return busyAuthentication(), nil
    }
    if err != nil {
        return Authentication{Error: fmt.Sprintf("%v", err), ErrorCode: errcode.ServerError}, nil
    }
    auth := Authentication{}
	populateAuthObject(&auth, true, verified)
    auth.User = verified.Email
    auth.SessionKey = key
    return auth, verified
}

func populateAuthObject(auth *Authentication, authorized bool, client *model.Client) {
    auth.Authenticated = authorized
	auth.Role = client.Role
	if client.IsTemporary {
		auth.IsTemporary = true
		auth.ExpiresDt = client.ExpiresDt
		auth.GeneratedPassword = !client.PasswordChosen
	}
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
