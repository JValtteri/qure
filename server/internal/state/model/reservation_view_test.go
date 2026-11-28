package model

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

func TestNewReservationViewCopiesNeededFields(t *testing.T) {
	res := Reservation{
		Id:         crypt.ID("r1"),
		Client:     crypt.ID("c1"),
		Size:       3,
		Confirmed:  2,
		Timeslot:   utils.Epoch(100),
		Expiration: utils.Epoch(200),
		Session:    crypt.Key("s1"),
		Error:      "err",
		Event: &Event{
			ID:        crypt.ID("e1"),
			Name:      "Event",
			DtStart:   10,
			DtEnd:     20,
			Timeslots: map[utils.Epoch]Timeslot{10: {Size: 1}},
		},
	}

	view := NewReservationView(res)
	if view.Id != "r1" || view.Client != "c1" || view.Size != 3 || view.Confirmed != 2 {
		t.Fatalf("unexpected view: %+v", view)
	}
	if view.Timeslot != 100 || view.Expiration != 200 || view.Session != "s1" || view.Error != "err" {
		t.Fatalf("unexpected view fields: %+v", view)
	}
	if view.EventID != "e1" || view.EventName != "Event" || view.DtStart != 10 || view.DtEnd != 20 {
		t.Fatalf("unexpected event fields: %+v", view)
	}
}
