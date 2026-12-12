package server

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/errcode"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/utils"
)

func TestSeatLimitErrorCarriesTheLimitOverHTTP(t *testing.T) {
	state.ResetEvents()
	state.ResetClients()
	state.ResetSettings()
	t.Cleanup(func() {
		state.ResetEvents()
		state.ResetClients()
		state.ResetSettings()
	})
	limited := state.GetSettings()
	limited.MaxSeatsPerUser = 2
	state.UpdateSettings(limited)
	slot := utils.EpochNow() + 86400
	eventID := httpOwnershipEvent(t, slot, slot)
	key := httpOwnershipUser(t, "http-seat-limit@example.com")

	reserve := func(size int) ware.ReservationResponse {
		body := utils.UnloadJSON(ware.ReserveRequest{
			User: "http-seat-limit@example.com", SessionKey: key, Fingerprint: "0.0.0.0",
			Size: size, EventID: eventID, Timeslot: slot,
		})
		return readReservationResponse(t, callHandler(makeReservation, "/api/user/reserve", body))
	}
	booked := reserve(2)
	if booked.ErrorCode != "" {
		t.Fatalf("booking up to the limit: %+v", booked)
	}
	if again := reserve(1); again.ErrorCode != errcode.SeatLimit || again.ErrorParams["max"] != "2" {
		t.Fatalf("booking over the limit: %+v", again)
	}
	over := httpAmend(t, key, 3, eventID, slot, booked.Id)
	if over.ErrorCode != errcode.SeatLimit || over.ErrorParams["max"] != "2" {
		t.Fatalf("amend over the limit: %+v", over)
	}
}
