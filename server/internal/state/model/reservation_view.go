package model

import (
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

// ReservationView is a small copy of reservation data for replies.
// It carries only fields needed by callers and omits event timeslot maps.
type ReservationView struct {
	Id          crypt.ID
	Client      crypt.ID
	Size        int
	Confirmed   int
	Timeslot    utils.Epoch
	Expiration  utils.Epoch
	Session     crypt.Key
	Error       string
	ErrorCode   string            // errcode constant, set together with Error
	ErrorParams map[string]string // values for the translated message

	EventID   crypt.ID
	EventName string
	DtStart   utils.Epoch
	DtEnd     utils.Epoch
}

func NewReservationView(res Reservation) ReservationView {
	view := ReservationView{
		Id:         res.Id,
		Client:     res.Client,
		Size:       res.Size,
		Confirmed:  res.Confirmed,
		Timeslot:   res.Timeslot,
		Expiration: res.Expiration,
		Session:    res.Session,
		Error:      res.Error,
	}
	if res.Event != nil {
		view.EventID = res.Event.ID
		view.EventName = res.Event.Name
		view.DtStart = res.Event.DtStart
		view.DtEnd = res.Event.DtEnd
	}
	return view
}
