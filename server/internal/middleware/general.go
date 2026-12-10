package middleware

import (
	"log"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
)

func GetEvents(rq EventRequest) []model.Event {
	isAdmin := checkStaffStatus(rq)
	events := state.GetEvents(isAdmin)
	for i := range events {
		events[i].LongDescription = ""
	}
	return events
}

func GetEvent(eventRequest EventRequest) EventDetailResponse {
	var clientID crypt.ID
	isAdmin := false
	client, err := state.ResumeSession(eventRequest.SessionKey, eventRequest.Fingerprint)
	if err == nil {
		isAdmin = client.IsStaff()
		clientID = client.Id
	}
	event, err := state.GetEvent(eventRequest.EventID, isAdmin)
	if err != nil {
		log.Printf("Error getting event: %v\n", err)
	}
	return EventDetailResponse{
		Event:			event,
		StaffSignedUp:	clientID != "" && event.HasStaffMember(clientID),
	}
}

func GetUserReservatoions(rq UserReservationsRequest) []ReservationResponse {
	return reservationViewsToResponses(state.GetReservationViewsBySession(rq.SessionKey))
}

func checkStaffStatus(rq EventRequest) bool {
	var isStaff = false
	client, err := state.ResumeSession(rq.SessionKey, rq.Fingerprint)
	if err == nil {
		isStaff = client.IsStaff()
	}
	return isStaff
}
