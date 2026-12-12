package state

import (
	"sync"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

const seatFingerprint = "0.0.0.0"

// seatLimitEvent creates an event with two roomy timeslots in the future, so
// reservations in them are unexpired, and sets the seat limit.
func seatLimitEvent(t *testing.T, limit int) (crypt.ID, utils.Epoch, utils.Epoch) {
	t.Helper()
	resetReservationState(t)
	ResetSettings()
	t.Cleanup(ResetSettings)
	setSeatLimit(limit)
	first := utils.EpochNow() + 86400
	second := first + 3600
	event := EventFromJson(testjson.EventJson)
	event.Timeslots[first] = model.Timeslot{Size: 100}
	event.Timeslots[second] = model.Timeslot{Size: 100}
	id, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	return id, first, second
}

func setSeatLimit(limit int) {
	current := GetSettings()
	current.MaxSeatsPerUser = limit
	UpdateSettings(current)
}

func book(session crypt.Key, email string, size int, eventID crypt.ID, slot utils.Epoch, id crypt.ID) model.ReservationView {
	return MakeReservation(session, email, seatFingerprint, crypt.HashFingerprint(seatFingerprint), size, eventID, slot, id)
}

func expectSeatLimit(t *testing.T, step string, view model.ReservationView, limit string) {
	t.Helper()
	if view.ErrorCode != errcode.SeatLimit {
		t.Fatalf("%s: ErrorCode %q (%s), want %q", step, view.ErrorCode, view.Error, errcode.SeatLimit)
	}
	if view.ErrorParams["max"] != limit {
		t.Errorf("%s: ErrorParams %v, want max=%s", step, view.ErrorParams, limit)
	}
}

func heldSeats(t *testing.T, eventID crypt.ID, slot utils.Epoch) int {
	t.Helper()
	event, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	timeslot := event.Timeslots[slot]
	return len(timeslot.Reservations) + len(timeslot.Queue)
}

func TestBookingUpToTheSeatLimitSucceeds(t *testing.T) {
	eventID, first, second := seatLimitEvent(t, 5)
	session := setupReservationClient(t, "limit-exact@example.com")

	if got := book(session, "limit-exact@example.com", 3, eventID, first, ""); got.ErrorCode != "" {
		t.Fatalf("first booking: %s", got.Error)
	}
	if got := book(session, "limit-exact@example.com", 2, eventID, second, ""); got.ErrorCode != "" {
		t.Fatalf("booking up to the limit: %s", got.Error)
	}
}

func TestBookingOverTheSeatLimitFailsAndBooksNothing(t *testing.T) {
	eventID, first, second := seatLimitEvent(t, 5)
	session := setupReservationClient(t, "limit-over@example.com")

	if got := book(session, "limit-over@example.com", 3, eventID, first, ""); got.ErrorCode != "" {
		t.Fatalf("first booking: %s", got.Error)
	}
	expectSeatLimit(t, "one seat over", book(session, "limit-over@example.com", 3, eventID, second, ""), "5")
	if held := heldSeats(t, eventID, second); held != 0 {
		t.Errorf("a refused booking left %d seats in the timeslot", held)
	}
	if views := GetReservationViewsBySession(session); len(views) != 1 {
		t.Errorf("a refused booking changed the client's reservations: %d", len(views))
	}
}

func TestQueuedSeatsCountTowardTheSeatLimit(t *testing.T) {
	resetReservationState(t)
	ResetSettings()
	t.Cleanup(ResetSettings)
	setSeatLimit(3)
	slot := utils.EpochNow() + 86400
	eventID := setupReservationEvent(t, 1, slot)
	session := setupReservationClient(t, "limit-queue@example.com")

	queued := book(session, "limit-queue@example.com", 3, eventID, slot, "")
	if queued.ErrorCode != "" || queued.Confirmed != 1 {
		t.Fatalf("partly queued booking: %+v", queued)
	}
	expectSeatLimit(t, "after queued seats", book(session, "limit-queue@example.com", 1, eventID, slot, ""), "3")
}

func TestExpiredReservationsDoNotCountTowardTheSeatLimit(t *testing.T) {
	resetReservationState(t)
	ResetSettings()
	t.Cleanup(ResetSettings)
	setSeatLimit(2)
	past := utils.Epoch(1100) // far in the past: its reservation has expired
	future := utils.EpochNow() + 86400
	event := EventFromJson(testjson.EventJson)
	event.Timeslots[past] = model.Timeslot{Size: 10}
	event.Timeslots[future] = model.Timeslot{Size: 10}
	eventID, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	session := setupReservationClient(t, "limit-expired@example.com")

	if got := book(session, "limit-expired@example.com", 2, eventID, past, ""); got.ErrorCode != "" {
		t.Fatalf("past booking: %s", got.Error)
	}
	if got := book(session, "limit-expired@example.com", 2, eventID, future, ""); got.ErrorCode != "" {
		t.Fatalf("an expired reservation counted toward the limit: %s", got.Error)
	}
}

// Whether a reservation still holds seats follows the current retention
// setting (timeslot start + RetentionSeconds), not the Expiration stored when
// it was made.
func TestSeatLimitFollowsTheCurrentRetention(t *testing.T) {
	resetReservationState(t)
	ResetSettings()
	t.Cleanup(ResetSettings)
	setSeatLimit(2)
	setRetention := func(seconds utils.Epoch) {
		current := GetSettings()
		current.RetentionSeconds = seconds
		UpdateSettings(current)
	}
	setRetention(3600)
	started := utils.EpochNow() - 2*3600 // started two hours ago
	future := utils.EpochNow() + 86400
	event := EventFromJson(testjson.EventJson)
	event.Timeslots[started] = model.Timeslot{Size: 10}
	event.Timeslots[future] = model.Timeslot{Size: 10}
	eventID, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	session := setupReservationClient(t, "limit-retention@example.com")
	if got := book(session, "limit-retention@example.com", 2, eventID, started, ""); got.ErrorCode != "" {
		t.Fatalf("booking a started timeslot: %s", got.Error)
	}

	// The stored expiry has passed, but with a day's retention the
	// reservation is unexpired and holds its seats.
	setRetention(86400)
	expectSeatLimit(t, "after a longer retention", book(session, "limit-retention@example.com", 1, eventID, future, ""), "2")

	// Back to an hour, it has expired and holds none.
	setRetention(3600)
	if got := book(session, "limit-retention@example.com", 2, eventID, future, ""); got.ErrorCode != "" {
		t.Fatalf("an expired reservation counted toward the limit: %s", got.Error)
	}
}

func TestZeroSeatLimitIsUnlimited(t *testing.T) {
	eventID, first, _ := seatLimitEvent(t, 0)
	session := setupReservationClient(t, "limit-none@example.com")

	if got := book(session, "limit-none@example.com", 50, eventID, first, ""); got.ErrorCode != "" {
		t.Fatalf("unlimited booking: %s", got.Error)
	}
}

func TestAnonymousBookingOverTheSeatLimitLeavesNoAccount(t *testing.T) {
	eventID, first, _ := seatLimitEvent(t, 2)

	if got := book("0", "anon-ok@example.com", 2, eventID, first, ""); got.ErrorCode != "" {
		t.Fatalf("anonymous booking up to the limit: %s", got.Error)
	}
	expectSeatLimit(t, "anonymous over", book("0", "anon-over@example.com", 3, eventID, first, ""), "2")
	if _, found := GetClientByEmail("anon-over@example.com"); found {
		t.Error("a refused anonymous booking must not leave a temporary account behind")
	}
}

func TestAmendIncreaseOverTheSeatLimitFails(t *testing.T) {
	eventID, first, second := seatLimitEvent(t, 5)
	session := setupReservationClient(t, "limit-amend@example.com")
	other := book(session, "limit-amend@example.com", 2, eventID, first, "")
	amended := book(session, "limit-amend@example.com", 2, eventID, second, "")
	if other.ErrorCode != "" || amended.ErrorCode != "" {
		t.Fatalf("setup bookings: %q %q", other.Error, amended.Error)
	}

	if got := book(session, "limit-amend@example.com", 3, eventID, second, amended.Id); got.ErrorCode != "" {
		t.Fatalf("amend up to the limit: %s", got.Error)
	}
	expectSeatLimit(t, "amend one over", book(session, "limit-amend@example.com", 4, eventID, second, amended.Id), "5")
	if view, _ := GetReservationView(amended.Id); view.Size != 3 {
		t.Errorf("a refused amend changed the size to %d", view.Size)
	}
}

func TestReducingAReservationIsAllowedOverALoweredLimit(t *testing.T) {
	eventID, first, _ := seatLimitEvent(t, 0)
	session := setupReservationClient(t, "limit-lowered@example.com")
	booked := book(session, "limit-lowered@example.com", 6, eventID, first, "")
	if booked.ErrorCode != "" {
		t.Fatalf("booking: %s", booked.Error)
	}

	setSeatLimit(2)
	if view, _ := GetReservationView(booked.Id); view.Size != 6 {
		t.Fatalf("lowering the limit changed an existing reservation: %d", view.Size)
	}
	if got := book(session, "limit-lowered@example.com", 4, eventID, first, booked.Id); got.ErrorCode != "" {
		t.Fatalf("reduce over the limit: %s", got.Error)
	}
	expectSeatLimit(t, "increase over a lowered limit", book(session, "limit-lowered@example.com", 5, eventID, first, booked.Id), "2")
}

func TestAdminAmendBypassesTheSeatLimit(t *testing.T) {
	eventID, first, _ := seatLimitEvent(t, 2)
	session := setupReservationClient(t, "limit-admin@example.com")
	booked := book(session, "limit-admin@example.com", 2, eventID, first, "")
	if booked.ErrorCode != "" {
		t.Fatalf("booking: %s", booked.Error)
	}

	if got := AdminAmendReservation(booked.Id, 8); got.ErrorCode != "" || got.Size != 8 {
		t.Fatalf("admin amend over the limit: %+v", got)
	}
}

func TestConcurrentBookingsCannotExceedTheSeatLimit(t *testing.T) {
	eventID, first, _ := seatLimitEvent(t, 5)
	session := setupReservationClient(t, "limit-race@example.com")

	const attempts = 10
	var wg sync.WaitGroup
	for range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			book(session, "limit-race@example.com", 2, eventID, first, "")
		}()
	}
	wg.Wait()

	total := 0
	for _, view := range GetReservationViewsBySession(session) {
		total += view.Size
	}
	if total != 4 {
		t.Fatalf("concurrent bookings hold %d seats, want 4 (two bookings of 2 under a limit of 5)", total)
	}
}
