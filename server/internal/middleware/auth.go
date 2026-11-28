package middleware

import (
	"errors"
	"fmt"
	"log"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state"
	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/state/model"
)


// Login with a regular account
func Login(rq LoginRequest) (Authentication) {
    client, found := state.GetClientByEmailCopy(rq.User)
    if !found {
        return Authentication{}
    }
    auth := checkPasswordAuthentication(client, rq.Password, rq.HashPrint)
    return auth
}

// Login using a reservation made without an account
// This feature has been removed as redundant
// func ReservationLogin(rq EventLogin) Authentication

func Logout(rq AuthenticateRequest) Authentication {
	auth := Authentication{}
	err := state.RemoveSession(rq.SessionKey)
	if err != nil {
		auth.Error = fmt.Sprintf("%v", err)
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
        }
    }
    if len(rq.Password) < c.GetConfig().MIN_PASSWORD_LENGTH {
        return RegistrationResponse{
            Error: fmt.Sprintf("Password length must be at least %v characters", c.GetConfig().MIN_PASSWORD_LENGTH),
        }
    }
    _, key, err := state.NewClientWithSession(role, rq.User, rq.Password, rq.HashPrint)
    if err != nil {
        return RegistrationResponse{Error: fmt.Sprintf("%v", err)}
    }
	return RegistrationResponse{key, role,  ""}
}

func MakeReservation(rq ReserveRequest) ReservationResponse {
	res := state.MakeReservation(
		rq.SessionKey,	rq.User,	rq.Fingerprint,	rq.HashPrint,
		rq.Size,		rq.EventID,	rq.Timeslot,	rq.Id,
	)
	return reservationViewToResponse(res)	// The state call returns a small reservation view
}

func CancelReservation(rq ReserveRequest) ReservationResponse {
	res := state.CancelReservation(
		rq.SessionKey,	rq.User,	rq.Fingerprint,	rq.HashPrint,
		0,				rq.EventID,	rq.Timeslot,	rq.Id,
	)
	return reservationViewToResponse(res)	// The state call returns a small reservation view
}

func ChangePassword(rq PasswordChangeRequest) PasswordChangeResponse {
	if len(rq.NewPassword) < c.GetConfig().MIN_PASSWORD_LENGTH {
		return PasswordChangeResponse{
			Error: fmt.Sprintf("Password length must be at least %v characters", c.GetConfig().MIN_PASSWORD_LENGTH),
		}
	}
	var failure = PasswordChangeResponse{
		Success: false,
		Error: "Authentication failed",
	}
	key, err := state.ChangePasswordAndRotate(
		rq.User,
		rq.SessionKey,
		rq.Fingerprint,
		rq.HashPrint,
		rq.Password,
		rq.NewPassword,
	)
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
	}
	client, found := state.GetClientByEmailCopy(rq.User)
	if !found {
		failure.Error = fmt.Sprintf("User '%v' not found\n", rq.User)
		return failure
	}
	auth := AuthenticateSession(AuthenticateRequest{rq.SessionKey, rq.Fingerprint})
	if !auth.Authenticated {
		return failure
	}
	auth = checkPasswordAuthentication(client, rq.Password, rq.HashPrint)
	if !auth.Authenticated {
		return failure
	}
	state.RemoveClient(client.Id)
	return SuccessResponse{
		Success: true,
	}
}

func checkPasswordAuthentication(
	client *model.Client,  password crypt.Key,  hashedFingerprint crypt.Hash,
) Authentication {
    authorized := crypt.CompareToHash(password, client.Password)
    if !authorized {
        log.Printf("Client '%v's' password didn't match\n", client.Email)
        return Authentication{}
    }
    auth := Authentication{}
	populateAuthObject(&auth, authorized, client.Role)
    key, err := state.AddSession(client.Id, client.Role, client.Email, false, hashedFingerprint)
    if err != nil {
        return Authentication{Error: fmt.Sprintf("%v", err)}
    }
    auth.User = client.Email
    auth.SessionKey = key
    return auth
}

func populateAuthObject(auth *Authentication, authorized bool, role string) {
    auth.Authenticated = authorized
	auth.Role = role
}
