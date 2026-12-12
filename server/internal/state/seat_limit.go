package state

import (
	"fmt"
	"strconv"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

// heldSeatsLocked sums the seats, confirmed plus queued, over the client's
// unexpired reservations, leaving out the reservation `except` (empty for
// none). Expiry follows the current retention setting (see
// reservationExpiry), not the stored Expiration, and matches what
// RemoveExpired removes. It requires the reservation and client locks.
func heldSeatsLocked(client *model.Client, except crypt.ID) int {
	if client == nil {
		return 0
	}
	now := utils.EpochNow()
	held := 0
	for _, owned := range client.Reservations {
		if owned == nil || owned.Id == except {
			continue
		}
		stored, found := reservations.ByID[owned.Id]
		if !found || reservationExpiry(stored.Timeslot) < now {
			continue
		}
		held += stored.Size
	}
	return held
}

// seatLimitErrorLocked checks that the client may hold `size` seats in one
// reservation on top of their other unexpired reservations (all of them but
// `except`). A nil client is a new temporary client, which holds none. It
// returns the errcode.SeatLimit response, or nil when the request fits or no
// limit is set. It requires the reservation and client locks; the settings
// lock is a leaf lock, so it may be taken here.
func seatLimitErrorLocked(client *model.Client, except crypt.ID, size int) *model.ReservationView {
	limit := GetSettings().MaxSeatsPerUser
	if limit <= 0 || heldSeatsLocked(client, except)+size <= limit {
		return nil
	}
	view := createErrorResponse(errcode.SeatLimit,
		fmt.Errorf("error creating a reservation: over the limit of %d seats per user", limit))
	view.ErrorParams = map[string]string{"max": strconv.Itoa(limit)}
	return &view
}

// seatLimitOnIncreaseLocked checks the seat limit for changing the client's
// stored reservation to `size` seats, whether it stays in its timeslot or
// moves. Only an increase is checked: reducing is always allowed, even over a
// limit that was lowered after the booking. The stored seats are left out of
// the count, since the change replaces them. It requires the same locks as
// seatLimitErrorLocked.
func seatLimitOnIncreaseLocked(client *model.Client, stored model.Reservation, size int) *model.ReservationView {
	if size <= stored.Size {
		return nil
	}
	return seatLimitErrorLocked(client, stored.Id, size)
}
