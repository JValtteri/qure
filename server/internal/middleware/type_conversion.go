package middleware

import (
	"github.com/JValtteri/qure/server/internal/state/model"
)

// reservationViewToResponse maps a small state view directly to the API
// response shape. The view carries no timeslot maps, so encoding cannot
// observe live state.
func reservationViewToResponse(view model.ReservationView) ReservationResponse {
	if view.Error != "" {
		return ReservationResponse{Error: view.Error, ErrorCode: view.ErrorCode, ErrorParams: view.ErrorParams}
	}
	return ReservationResponse{
		Id:         view.Id,
		EventID:    view.EventID,
		ClientID:   view.Client,
		Size:       view.Size,
		Confirmed:  view.Confirmed,
		Timeslot:   view.Timeslot,
		Expiration: view.Expiration,
		Error:      view.Error,
		ErrorCode:  view.ErrorCode,
		Session:    view.Session,
		Event: Event{
			ID:      view.EventID,
			Name:    view.EventName,
			DtStart: view.DtStart,
			DtEnd:   view.DtEnd,
		},
	}
}

func reservationViewsToResponses(views []model.ReservationView) []ReservationResponse {
	var responses []ReservationResponse
	for _, view := range views {
		responses = append(responses, reservationViewToResponse(view))
	}
	return responses
}
