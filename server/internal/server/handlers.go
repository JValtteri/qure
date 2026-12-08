package server

import (
	"net/http"

	c "github.com/JValtteri/qure/server/internal/config"
	ware "github.com/JValtteri/qure/server/internal/middleware"
)


func getEvents(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventRequest{}, ware.GetEvents, true)
}

func getEvent(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventRequest{}, ware.GetEvent, false)
}

func authenticateSession(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.AuthenticateRequest{}, ware.AuthenticateSession, true)
}

func loginUser(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.LoginRequest{}, ware.Login, false)
}

func logoutUser(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.AuthenticateRequest{}, ware.Logout, true)
}

func userReservations(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.UserReservationsRequest{}, ware.GetUserReservatoions, true)
}

func makeReservation(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.ReserveRequest{}, ware.MakeReservation, false)
}

func editReservation(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.ReserveRequest{}, ware.MakeReservation, false)
}

func cancelReservation(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.ReserveRequest{}, ware.CancelReservation, false)
}

func registerUser(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.RegisterRequest{}, ware.Register, false)
}

// loginWithReservation (ware.EventLogin{}, ware.ReservationLogin) was removed
// Duplicate of login system creates duplicate of everything in backend and fron
// and is ultimately unnecessary.
//
// Now anonymopus reservation creates an account with the
// _email_			as username and
// _reservation.Id_ as password

func changePassword(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.PasswordChangeRequest{}, ware.ChangePassword, false)
}

func deleteUser(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EnhancedUserRequest{}, ware.RemoveUser, false)
}

func createEvent(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventManipulationRequest{}, ware.MakeEvent, false)
}

func editEvent(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventManipulationRequest{}, ware.EditEvent, false)
}

func deleteEvent(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventManipulationRequest{}, ware.DeleteEvent, false)
}

func getEventReservations(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EventRequest{}, ware.GetEventReservations, false)
}

func adminUserReservations(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EnhancedUserRequest{}, ware.AdminListUserReservatoions, false)
}

func getAllUsers(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.AuthenticateRequest{}, ware.ListAllUsers, true)
}

func adminDeleteUser(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.EnhancedUserRequest{}, ware.AdminRemoveUser, false)
}

func adminChangeUserRole(w http.ResponseWriter, request *http.Request) {
	genericHandler(w, request, ware.RoleChangeRequest{}, ware.AdminChangeUserRole, false)
}

func genericHandler [R ware.Request, P ware.Response](
	w http.ResponseWriter,	request *http.Request,
	requestType R,			middlewareFunction func(R)P,
	allowEmpty bool,
) {
	request.Body = http.MaxBytesReader(w, request.Body, c.GetConfig().REQUEST_SIZE_LIMIT)
	req, err := loadRequestBody(request, ware.UniversalRequest{}, allowEmpty)
	if err != nil {
		rejectBadRequest(w, request, req, err)
		return
	}
	fingerprint := Fingerprint(request)
	sessionKey := getCookie(request, "sessionKey")
	appendFields(&req, fingerprint, sessionKey)
	convertTo(&requestType, req)
	if validator, ok := any(&requestType).(requestValidator); ok {
		if fields := validator.Validate(request.URL.Path); len(fields) > 0 {
			rejectValidation(w, request, req, fields)
			return
		}
	}
	response := middlewareFunction(requestType)
	sendJsonResponse(w, response)
}
