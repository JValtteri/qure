package middleware

import (
	"errors"
	"fmt"
	"log"
	"slices"

	c "github.com/JValtteri/qure/server/internal/config"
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

	authorized, username, err := enhancedAdminAuthority(state.Credentials{
		User:        rq.User,
		SessionKey:  rq.SessionKey,
		Fingerprint: rq.Fingerprint,
		Password:    rq.Password,
	})
	if !authorized {
		log.Print(logGdprFormat(username, action, false))
		if errors.Is(err, crypt.ErrBusy) {
			return busySuccessResponse()
		}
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

// AdminChangeUserPassword sets a new password for any user. Password holds the
// acting admin's own password, which confirms the action; NewPassword is the
// user's new password. All of the user's sessions end. Every attempt is logged
// as a GDPR processing event.
func AdminChangeUserPassword(rq PasswordChangeRequest) SuccessResponse {
	if len(rq.NewPassword) < c.GetConfig().MIN_PASSWORD_LENGTH {
		return SuccessResponse{
			Error:       fmt.Sprintf("Password length must be at least %v characters", c.GetConfig().MIN_PASSWORD_LENGTH),
			ErrorCode:   errcode.PasswordTooShort,
			ErrorParams: minLengthParams(c.GetConfig().MIN_PASSWORD_LENGTH),
		}
	}
	var failure = SuccessResponse{
		Success:   false,
		Error:     "Authentication failed",
		ErrorCode: errcode.AuthFailed,
	}
	var action = fmt.Sprintf("change user: '%s's' password", rq.User)

	authorized, username, err := enhancedAdminAuthority(state.Credentials{
		User:        rq.User,
		SessionKey:  rq.SessionKey,
		Fingerprint: rq.Fingerprint,
		Password:    rq.Password,
	})
	if !authorized {
		log.Print(logGdprFormat(username, action, false))
		if errors.Is(err, crypt.ErrBusy) {
			return busySuccessResponse()
		}
		return failure
	}
	log.Print(logGdprFormat(username, action, true))

	client, found := state.GetClientByEmail(rq.User)
	if !found {
		failure.Error = fmt.Sprintf("User '%v' not found\n", rq.User)
		failure.ErrorCode = errcode.UserNotFound
		return failure
	}
	if err := state.ResetClientPassword(client.Id, rq.NewPassword); errors.Is(err, crypt.ErrBusy) {
		return busySuccessResponse()
	} else if err != nil {
		failure.Error = fmt.Sprintf("User '%v' not found\n", rq.User)
		failure.ErrorCode = errcode.UserNotFound
		return failure
	}
	return SuccessResponse{Success: true}
}

func AdminRemoveUser(rq EnhancedUserRequest) SuccessResponse {
	var failure = SuccessResponse{
		Success:   false,
		Error:     "Authentication failed",
		ErrorCode: errcode.AuthFailed,
	}
	var action = fmt.Sprintf("delete user: '%s's' role", rq.User)

	authorized, username, err := enhancedAdminAuthority(state.Credentials{
		User:        rq.User,
		SessionKey:  rq.SessionKey,
		Fingerprint: rq.Fingerprint,
		Password:    rq.Password,
	})
	if !authorized {
		log.Print(logGdprFormat(username, action, false))
		if errors.Is(err, crypt.ErrBusy) {
			return busySuccessResponse()
		}
		return failure
	}
	log.Print(logGdprFormat(username, action, true))
	client, found := state.GetClientByEmail(rq.User)
	if !found {
		// Deletion errors neither echo the user nor say whether it exists.
		failure.Error = "Couldn't delete the account"
		failure.ErrorCode = errcode.DeleteFailed
		return failure
	}
	state.RemoveClient(client.Id)

	return SuccessResponse{
		Success: true,
	}
}

// AdminAmendReservation changes the size of any reservation. Changes to
// another user's booking are logged as GDPR processing events.
func AdminAmendReservation(rq AdminReservationRequest) ReservationResponse {
	action := fmt.Sprintf("change reservation '%s' size to %d", rq.Id, rq.Size)
	if !adminActionAuthorized(rq.SessionKey, rq.Fingerprint, action) {
		return ReservationResponse{Error: "Authentication failed", ErrorCode: errcode.AuthFailed}
	}
	return reservationViewToResponse(state.AdminAmendReservation(rq.Id, rq.Size))
}

// AdminCancelReservation removes any reservation. Removing another user's
// booking is logged as a GDPR processing event.
func AdminCancelReservation(rq AdminReservationRequest) ReservationResponse {
	action := fmt.Sprintf("cancel reservation '%s'", rq.Id)
	if !adminActionAuthorized(rq.SessionKey, rq.Fingerprint, action) {
		return ReservationResponse{Error: "Authentication failed", ErrorCode: errcode.AuthFailed}
	}
	return reservationViewToResponse(state.AdminCancelReservation(rq.Id))
}

// AdminRevealReservationEmail returns the email of a reservation's owner.
// Reservation lists never carry it; every reveal is logged to comply with
// GDPR Article 33:1,3 and Article 34:6.
func AdminRevealReservationEmail(rq AdminReservationRequest) ReservationEmailResponse {
	action := fmt.Sprintf("email of reservation '%s''s owner", rq.Id)
	if !adminActionAuthorized(rq.SessionKey, rq.Fingerprint, action) {
		return ReservationEmailResponse{Error: "Authentication failed", ErrorCode: errcode.AuthFailed}
	}
	email, found := state.GetReservationOwnerEmail(rq.Id)
	if !found {
		return ReservationEmailResponse{Error: "Reservation not found", ErrorCode: errcode.ReservationNotFound}
	}
	return ReservationEmailResponse{Email: email}
}

// adminActionAuthorized checks admin authority and writes the GDPR record
// for the action, with the acting admin's identity, on success and failure.
func adminActionAuthorized(sessionKey crypt.Key, fingerprint string, action string) bool {
	username := ""
	if reqUser, found := state.GetClientBySession(sessionKey); found {
		username = reqUser.Email
	}
	authorized, _ := adminAuthority(sessionKey, fingerprint)
	log.Print(logGdprFormat(username, action, authorized))
	return authorized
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
	if errors.Is(err, crypt.ErrBusy) {
		return false, username, err
	}
	if err != nil {
		log.Printf("Admin authentication failed: Key: %v, authError: %v\n", credentials.SessionKey, err)
		return false, username, fmt.Errorf("Authentication failed")
	}
	return true, username, nil
}

func busySuccessResponse() SuccessResponse {
	return SuccessResponse{Success: false, Error: busyMessage, ErrorCode: errcode.ServerBusy}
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
