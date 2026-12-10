package middleware

import (
	"errors"
	"fmt"
	"log"
	"slices"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
)

func MakeEvent(rq EventManipulationRequest) EventManipulationResponse {
	authorized, err := adminAuthority(rq.SessionKey, rq.Fingerprint)
	if !authorized {
		return EventManipulationResponse{Error: fmt.Sprintf("%v", err), ErrorCode: errcode.AuthFailed}
	}
	id, err := state.CreateEvent(rq.Event)
	if err != nil {
		log.Printf("Error creating event from JSON: %v\n", err)
	}
	return EventManipulationResponse{EventID: id}
}

func EditEvent(rq EventManipulationRequest) EventManipulationResponse {
	authorized, err := adminAuthority(rq.SessionKey, rq.Fingerprint)
	if !authorized {
		return EventManipulationResponse{Error: fmt.Sprintf("%v", err), ErrorCode: errcode.AuthFailed}
	}
	id, err := state.EditEvent(rq.Event)
	if err != nil {
		code := errcode.ServerError
		if errors.Is(err, state.ErrEventNotFound) {
			code = errcode.EventNotFound
		}
		return EventManipulationResponse{
			EventID: id,
			Error: fmt.Sprintf("Error editing event: %v\n", err),
			ErrorCode: code,
		}
	}
	return EventManipulationResponse{EventID: id}
}

func DeleteEvent(rq EventManipulationRequest) EventManipulationResponse {
	authorized, err := adminAuthority(rq.SessionKey, rq.Fingerprint)
	if !authorized {
		return EventManipulationResponse{Error: fmt.Sprintf("%v", err), ErrorCode: errcode.AuthFailed}
	}
	ok := state.RemoveEvent(rq.Event.ID)
	if !ok {
		return EventManipulationResponse{Error: "Event not found", ErrorCode: errcode.EventNotFound}
	}
	return EventManipulationResponse{}
}

func GetEventReservations(req EventRequest) []ReservationResponse {
	var response []ReservationResponse

	authorized, err := staffAuthority(req.SessionKey, req.Fingerprint)
	if !authorized {
		return response
	}
	eventReservations, err := state.GetEventReservations(req.EventID)
	if err != nil {
		return response
	}
	return reservationViewsToResponses(eventReservations)
}

// Requests list of all users. Access attempts to PII are logged to comply with GDPR Article 33:1,3 and Article 34:6
func ListAllUsers(rq AuthenticateRequest) []model.Client {
	var response []model.Client
	var reqUser, found = state.GetClientBySession(rq.SessionKey)
	var action = "list of all users"
	var username = ""

	if found {
		username = reqUser.Email
	}
	authorized, _ := adminAuthority(rq.SessionKey, rq.Fingerprint)
	if !authorized {
		log.Print(logGdprFormat(username, action, false))
		return response
	}
	log.Print(logGdprFormat(username, action, true))
	var clients = state.GetAllClients(authorized)

	return clients
}

func AdminListUserReservatoions(rq EnhancedUserRequest) []ReservationResponse {
	var failure []ReservationResponse
	var action = fmt.Sprintf("list user: '%s's' reservations", rq.User)

	authorized, username, _ := enhancedAdminAuthority(state.Credentials{
		User:        rq.User,
		SessionKey:  rq.SessionKey,
		Fingerprint: rq.Fingerprint,
		Password:    rq.Password,
	})
	if !authorized {
		log.Print(logGdprFormat(username, action, false))
		return failure
	}
	log.Print(logGdprFormat(username, action, true))

	client, found := state.GetClientByEmail(rq.User)
	if !found {
		return nil
	}
	return reservationViewsToResponses(state.GetClientReservationViews(client.Id))
}

func AdminChangeUserRole(rq RoleChangeRequest) SuccessResponse {
	var failure = SuccessResponse{
		Success:   false,
		Error:     "Authentication failed",
		ErrorCode: errcode.AuthFailed,
	}
	var action = fmt.Sprintf("change user: '%s's' role to '%s'", rq.User, rq.Role)

	authorized, username, _ := enhancedAdminAuthority(state.Credentials{
		User:        rq.User,
		SessionKey:  rq.SessionKey,
		Fingerprint: rq.Fingerprint,
		Password:    rq.Password,
	})
	if !authorized {
		log.Print(logGdprFormat(username, action, false))
		return failure
	}
	log.Print(logGdprFormat(username, action, true))

	client, found := state.GetClientByEmail(rq.User)
	if !found {
		failure.Error = fmt.Sprintf("User '%v' not found\n", rq.User)
		failure.ErrorCode = errcode.UserNotFound
		return failure
	}
	state.ChangeClientRole(client.Id, rq.Role)

	return SuccessResponse{
		Success: true,
	}
}

func AdminRemoveUser(rq EnhancedUserRequest) SuccessResponse {
	var failure = SuccessResponse{
		Success:   false,
		Error:     "Authentication failed",
		ErrorCode: errcode.AuthFailed,
	}
	var action = fmt.Sprintf("delete user: '%s's' role", rq.User)

	authorized, username, _ := enhancedAdminAuthority(state.Credentials{
		User:        rq.User,
		SessionKey:  rq.SessionKey,
		Fingerprint: rq.Fingerprint,
		Password:    rq.Password,
	})
	if !authorized {
		log.Print(logGdprFormat(username, action, false))
		return failure
	}
	log.Print(logGdprFormat(username, action, true))
	client, found := state.GetClientByEmail(rq.User)
	if !found {
		failure.Error = fmt.Sprintf("User '%v' not found\n", rq.User)
		failure.ErrorCode = errcode.UserNotFound
		return failure
	}
	state.RemoveClient(client.Id)

	return SuccessResponse{
		Success: true,
	}
}

// Checks for valid staff authority
func staffAuthority(sessionKey crypt.Key, fingerprint string) (bool, error) {
	auth := AuthenticateSession(AuthenticateRequest{sessionKey, fingerprint})
	if !auth.Authenticated || !slices.Contains([]string{"staff", "admin"}, auth.Role) {
		log.Printf(
			"Staff authentication failed: Auth: %v, Role: %v, Key: %v, authError: %v\n",
			auth.Authenticated, auth.Role, sessionKey, auth.Error,
		)
		return false, fmt.Errorf("Authentication failed")
	}
	return true, nil
}

// Checks for valid admin authority
func adminAuthority(sessionKey crypt.Key, fingerprint string) (bool, error) {
	auth := AuthenticateSession(AuthenticateRequest{sessionKey, fingerprint})
	if !auth.Authenticated || auth.Role != "admin" {
		log.Printf(
			"Admin authentication failed: Auth: %v, Role: %v, Key: %v, authError: %v\n",
			auth.Authenticated, auth.Role, sessionKey, auth.Error,
		)
		return false, fmt.Errorf("Authentication failed")
	}
	return true, nil
}

// Checks for valid admin authority and password without creating a session.
// The returned identity is the same live client snapshot on success and
// failure, so callers can use it for both GDPR access records.
func enhancedAdminAuthority(credentials state.Credentials) (bool, string, error) {
	username, err := state.VerifyEnhancedAdminAuthority(credentials)
	if err != nil {
		log.Printf("Admin authentication failed: Key: %v, authError: %v\n", credentials.SessionKey, err)
		return false, username, fmt.Errorf("Authentication failed")
	}
	return true, username, nil
}

func logGdprFormat(username string, requestedAction string, success bool) string {
	// [Unknown] is reserved for requests whose session key identifies no
	// client at all. Once a client is identifiable, the authority check returns
	// its email on both success and failure, so a failed authorization never
	// loses the actor's identity (and the target account is not used as actor).
	if username == "" {
		username = "[Unknown]"
	}
	var successTxt = "[AUTHENTICATION FAILED]"
	if success {
		successTxt = ""
	}
	return fmt.Sprintf("[GDPR]: '%v' requested %s. %v\n", username, requestedAction, successTxt)
}
