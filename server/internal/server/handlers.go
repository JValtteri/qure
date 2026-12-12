package server

import (
	"net/http"

	c "github.com/JValtteri/qure/server/internal/config"
	ware "github.com/JValtteri/qure/server/internal/middleware"
)


func getEvents(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventRequest{}, ware.GetEvents, optionalBody)
}

func getEvent(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventRequest{}, ware.GetEvent, requiredBody)
}

func authenticateSession(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.AuthenticateRequest{}, ware.AuthenticateSession, optionalBody)
}

// loginUser logs in with the trusted-device cookie the browser sent, if any,
// and sets a fresh one after a successful login. It also expires any
// session cookie left over under the pre-__Host- name.
func loginUser(w http.ResponseWriter, request *http.Request) {
	clearLegacySessionCookie(w)
	deviceToken := getCookie(request, trustedDeviceCookieName())
	login := func(rq ware.LoginRequest) ware.Authentication {
		auth := ware.LoginWithDevice(rq, deviceToken)
		setTrustedDeviceCookie(w, auth.DeviceToken)
		return auth
	}
	genericHandler(w, request, ware.LoginRequest{}, login, requiredBody)
}

func logoutUser(w http.ResponseWriter, request *http.Request) {
	clearSessionCookie(w)
	clearLegacySessionCookie(w)
	genericHandler(w, request, ware.AuthenticateRequest{}, ware.Logout, optionalBody)
}

func userReservations(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.UserReservationsRequest{}, ware.GetUserReservatoions, optionalBody)
}

func makeReservation(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.ReserveRequest{}, ware.MakeReservation, requiredBody)
}

func editReservation(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.ReserveRequest{}, ware.MakeReservation, requiredBody)
}

func cancelReservation(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.ReserveRequest{}, ware.CancelReservation, requiredBody)
}

func registerUser(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.RegisterRequest{}, ware.Register, requiredBody)
}

// loginWithReservation (ware.EventLogin{}, ware.ReservationLogin) was removed
// Duplicate of login system creates duplicate of everything in backend and fron
// and is ultimately unnecessary.
//
// Now anonymopus reservation creates an account with the
// _email_			as username and
// _reservation.Id_ as password

func changePassword(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.PasswordChangeRequest{}, ware.ChangePassword, requiredBody)
}

func convertAccount(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.ConvertAccountRequest{}, ware.ConvertAccount, requiredBody)
}

// deleteUser removes the caller's own account. Like logout, a successful
// deletion tells the browser to drop the session cookie; a failed one leaves
// it alone, so a mistyped password does not log the user out.
func deleteUser(w http.ResponseWriter, request *http.Request) {
	removeAndClear := func(rq ware.EnhancedUserRequest) ware.SuccessResponse {
		response := ware.RemoveUser(rq)
		if response.Success {
			clearSessionCookie(w)
		}
		return response
	}
	genericHandler(w, request, ware.EnhancedUserRequest{}, removeAndClear, requiredBody)
}

func createEvent(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventManipulationRequest{}, ware.MakeEvent, requiredBody)
}

func editEvent(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventManipulationRequest{}, ware.EditEvent, requiredBody)
}

func deleteEvent(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventManipulationRequest{}, ware.DeleteEvent, requiredBody)
}

func staffSignup(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventRequest{}, ware.StaffSignup, requiredBody)
}

func staffCancel(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventRequest{}, ware.StaffCancel, requiredBody)
}

func getEventReservations(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventRequest{}, ware.GetEventReservations, requiredBody)
}

func adminUserReservations(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EnhancedUserRequest{}, ware.AdminListUserReservatoions, requiredBody)
}

func getAllUsers(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.AuthenticateRequest{}, ware.ListAllUsers, optionalBody)
}

func adminDeleteUser(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EnhancedUserRequest{}, ware.AdminRemoveUser, requiredBody)
}

func adminChangeUserRole(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.RoleChangeRequest{}, ware.AdminChangeUserRole, requiredBody)
}

func adminChangeUserPassword(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.PasswordChangeRequest{}, ware.AdminChangeUserPassword, requiredBody)
}

func adminAmendReservation(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.AdminReservationRequest{}, ware.AdminAmendReservation, requiredBody)
}

func adminCancelReservation(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.AdminReservationRequest{}, ware.AdminCancelReservation, requiredBody)
}

func adminRevealReservationEmail(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.AdminReservationRequest{}, ware.AdminRevealReservationEmail, requiredBody)
}

func getSystemSettings(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.AuthenticateRequest{}, ware.GetSystemSettings, optionalBody)
}

func updateSystemSettings(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.SettingsUpdateRequest{}, ware.UpdateSystemSettings, requiredBody)
}

func getPublicSettings(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.AuthenticateRequest{}, ware.GetPublicSettings, optionalBody)
}

// bodyPolicy says whether an endpoint accepts an empty request body.
type bodyPolicy bool

const (
	requiredBody bodyPolicy = false
	optionalBody bodyPolicy = true
)

func genericHandler [R ware.Request, P ware.Response](
	w http.ResponseWriter,	request *http.Request,
	requestType R,			middlewareFunction func(R)P,
	body bodyPolicy,
) {
	request.Body = http.MaxBytesReader(w, request.Body, c.GetConfig().REQUEST_SIZE_LIMIT)
	requestType, err := loadRequestBody(request, requestType, body)
	req := toUniversal(requestType)
	if err != nil {
		rejectBadRequest(w, request, req, err)
		return
	}
	fingerprint := Fingerprint(request)
	sessionKey := getCookie(request, sessionCookieName())
	appendFields(&req, fingerprint, sessionKey)
	convertTo(&requestType, req)
	if validator, ok := any(&requestType).(requestValidator); ok {
		if fields := validator.Validate(request.URL.Path); len(fields) > 0 {
			rejectValidation(w, request, req, fields)
			return
		}
	}
	response := middlewareFunction(requestType)
	setIssuedSessionCookie(w, req.SessionKey, response)
	sendJsonResponse(w, response)
}
