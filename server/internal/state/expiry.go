package state

import (
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

// RemovedCounts reports what one cleanup pass removed.
type RemovedCounts struct {
	Reservations int
	Events       int
	Clients      int
}

// Any reports whether the pass removed something.
func (r RemovedCounts) Any() bool {
	return r.Reservations > 0 || r.Events > 0 || r.Clients > 0
}

// reservationExpiry is computed from the current retention setting, not from
// the stored Expiration, so a changed setting applies to every reservation.
// settingsMu is a leaf lock, so this may be called under the state locks.
func reservationExpiry(timeslot utils.Epoch) utils.Epoch {
	return timeslot + GetSettings().RetentionSeconds
}

// newReservationView is the one place reservation replies are built, so the
// expiry users are shown follows the current setting.
func newReservationView(res model.Reservation) model.ReservationView {
	view := model.NewReservationView(res)
	view.Expiration = reservationExpiry(res.Timeslot)
	return view
}

// reservationViewWithError is the reply for a change that may have failed:
// errorCode is the failure's errcode, or empty on success.
func reservationViewWithError(res model.Reservation, errorCode string) model.ReservationView {
	view := newReservationView(res)
	view.ErrorCode = errorCode
	return view
}

// eventEnd is the later of the event end and the start of its last timeslot.
func eventEnd(event model.Event) utils.Epoch {
	end := event.DtEnd
	for slot := range event.Timeslots {
		end = max(end, slot)
	}
	return end
}

// RemoveExpired removes, in one locked pass, the reservations whose timeslot
// started more than the retention time before now, the events (with all
// their reservations) that ended more than the retention time before now,
// and then the temporary accounts that expired before now and hold no
// remaining reservations. An entry exactly at its expiry time is kept.
func RemoveExpired(now utils.Epoch) RemovedCounts {
	unlock := lockAllStateWrite()
	defer unlock()
	retention := GetSettings().RetentionSeconds

	expiredEvents := map[crypt.ID]bool{}
	for id, event := range events {
		if eventEnd(event)+retention < now {
			expiredEvents[id] = true
		}
	}

	var removed RemovedCounts
	// The normal removal path keeps the timeslots, client and email indexes
	// consistent, and advances the queue of an event that stays.
	removeReservationsMatchingLocked(func(res model.Reservation) bool {
		inExpiredEvent := res.Event != nil && expiredEvents[res.Event.ID]
		if inExpiredEvent || res.Timeslot+retention < now {
			removed.Reservations++
			return true
		}
		return false
	})
	for id := range expiredEvents {
		delete(events, id)
		removed.Events++
	}
	removed.Clients = removeExpiredTemporaryClientsLocked(now)
	return removed
}

// removeExpiredTemporaryClientsLocked removes, through the full account
// cleanup path, the temporary accounts whose expiry is before now and that
// hold no reservation. Staff and admin accounts are never removed by expiry,
// even when they began as temporary accounts. It requires the event, reservation and client write
// locks in that order.
func removeExpiredTemporaryClientsLocked(now utils.Epoch) int {
	holdsReservation := map[crypt.ID]bool{}
	for _, res := range reservations.ByID {
		holdsReservation[res.Client] = true
	}
	removed := 0
	for id, client := range clients.ByID {
		if client.IsTemporary && !client.IsStaff() && client.ExpiresDt < now && !holdsReservation[id] {
			removeClientLocked(client)
			removed++
		}
	}
	return removed
}
