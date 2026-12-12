package state

import (
	"fmt"
	"reflect"
	"sync"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

// moveFixture is an event in the future with a small source timeslot, a
// roomy target, a one-seat target and a closed one.
type moveFixture struct {
	eventID                crypt.ID
	from, to, tiny, closed utils.Epoch
}

func newMoveFixture(t *testing.T) moveFixture {
	t.Helper()
	resetReservationState(t)
	ResetSettings()
	t.Cleanup(ResetSettings)
	base := utils.EpochNow() + 86400
	f := moveFixture{from: base, to: base + 3600, tiny: base + 7200, closed: base + 10800}
	event := EventFromJson(testjson.EventJson)
	event.Timeslots = map[utils.Epoch]model.Timeslot{
		f.from:   {Size: 2},
		f.to:     {Size: 5},
		f.tiny:   {Size: 1},
		f.closed: {Size: 0},
	}
	id, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	f.eventID = id
	return f
}

func (f moveFixture) slot(t *testing.T, at utils.Epoch) model.Timeslot {
	t.Helper()
	event, err := GetEvent(f.eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	return event.Timeslots[at]
}

// moveSnapshot is the reservation, its owner's list and every timeslot.
type moveSnapshot struct {
	Views     []model.ReservationView
	Timeslots map[utils.Epoch]model.Timeslot
}

func (f moveFixture) snapshot(t *testing.T, sessions ...crypt.Key) moveSnapshot {
	t.Helper()
	snap := moveSnapshot{Timeslots: map[utils.Epoch]model.Timeslot{}}
	for _, session := range sessions {
		snap.Views = append(snap.Views, GetReservationViewsBySession(session)...)
	}
	for _, at := range []utils.Epoch{f.from, f.to, f.tiny, f.closed} {
		slot := f.slot(t, at)
		slot.Reservations = append([]crypt.ID{}, slot.Reservations...)
		slot.Queue = append([]crypt.ID{}, slot.Queue...)
		snap.Timeslots[at] = slot
	}
	return snap
}

func mustBook(t *testing.T, session crypt.Key, email string, size int, eventID crypt.ID, slot utils.Epoch) model.ReservationView {
	t.Helper()
	view := book(session, email, size, eventID, slot, "")
	if view.ErrorCode != "" {
		t.Fatalf("booking %s: %s", email, view.Error)
	}
	return view
}

func TestMoveToASlotWithRoomConfirmsThereAndPromotesTheOldQueue(t *testing.T) {
	f := newMoveFixture(t)
	mover := setupReservationClient(t, "mover@example.com")
	waiter := setupReservationClient(t, "waiter@example.com")
	moved := mustBook(t, mover, "mover@example.com", 2, f.eventID, f.from)
	queued := mustBook(t, waiter, "waiter@example.com", 1, f.eventID, f.from)
	if queued.Confirmed != 0 {
		t.Fatalf("the second booking should queue: %+v", queued)
	}

	reply := book(mover, "", 3, f.eventID, f.to, moved.Id)

	if reply.ErrorCode != "" {
		t.Fatalf("move: %s", reply.Error)
	}
	if reply.Id != moved.Id || reply.Timeslot != f.to || reply.Size != 3 || reply.Confirmed != 3 {
		t.Errorf("move reply: %+v", reply)
	}
	if reply.Expiration != reservationExpiry(f.to) {
		t.Errorf("expiry %v follows the old timeslot, want %v", reply.Expiration, reservationExpiry(f.to))
	}
	if target := f.slot(t, f.to); countID(target.Reservations, moved.Id) != 3 || len(target.Queue) != 0 || target.Reserved != 3 {
		t.Errorf("target timeslot: %+v", target)
	}
	source := f.slot(t, f.from)
	if countID(source.Reservations, moved.Id) != 0 || countID(source.Queue, moved.Id) != 0 {
		t.Errorf("the moved reservation is still in the old timeslot: %+v", source)
	}
	if countID(source.Reservations, queued.Id) != 1 || len(source.Queue) != 0 || source.Reserved != 1 {
		t.Errorf("the old timeslot's queue did not advance: %+v", source)
	}
	if view, _ := GetReservationView(queued.Id); view.Confirmed != 1 {
		t.Errorf("the queued reservation was not promoted: %+v", view)
	}
	views := GetReservationViewsBySession(mover)
	if len(views) != 1 || views[0].Id != moved.Id || views[0].Timeslot != f.to || views[0].Size != 3 {
		t.Errorf("the mover's reservations: %+v", views)
	}
}

func TestMoveToAFullSlotQueuesThere(t *testing.T) {
	f := newMoveFixture(t)
	mover := setupReservationClient(t, "mover-full@example.com")
	holder := setupReservationClient(t, "holder@example.com")
	moved := mustBook(t, mover, "mover-full@example.com", 2, f.eventID, f.from)
	mustBook(t, holder, "holder@example.com", 1, f.eventID, f.tiny)

	reply := book(mover, "", 2, f.eventID, f.tiny, moved.Id)

	if reply.ErrorCode != "" {
		t.Fatalf("move: %s", reply.Error)
	}
	if reply.Id != moved.Id || reply.Timeslot != f.tiny || reply.Confirmed != 0 || reply.Size != 2 {
		t.Errorf("move reply: %+v", reply)
	}
	if target := f.slot(t, f.tiny); countID(target.Queue, moved.Id) != 2 || countID(target.Reservations, moved.Id) != 0 {
		t.Errorf("target timeslot: %+v", target)
	}
	if source := f.slot(t, f.from); len(source.Reservations) != 0 || source.Reserved != 0 {
		t.Errorf("the old timeslot still holds seats: %+v", source)
	}
}

func TestRefusedMovesLeaveBothSlotsUnchanged(t *testing.T) {
	f := newMoveFixture(t)
	setSeatLimit(3)
	mover := setupReservationClient(t, "mover-refused@example.com")
	moved := mustBook(t, mover, "mover-refused@example.com", 2, f.eventID, f.from)
	before := f.snapshot(t, mover)

	cases := map[string]struct {
		view model.ReservationView
		code string
	}{
		"closed":      {book(mover, "", 2, f.eventID, f.closed, moved.Id), errcode.TimeslotClosed},
		"unknown":     {book(mover, "", 2, f.eventID, f.to+1, moved.Id), errcode.ReservationFailed},
		"over limit":  {book(mover, "", 4, f.eventID, f.to, moved.Id), errcode.SeatLimit},
		"other event": {book(mover, "", 2, "no-such-event", f.to, moved.Id), errcode.ReservationFailed},
	}
	for name, c := range cases {
		if c.view.ErrorCode != c.code {
			t.Errorf("%s: ErrorCode %q (%s), want %q", name, c.view.ErrorCode, c.view.Error, c.code)
		}
	}
	if after := f.snapshot(t, mover); !reflect.DeepEqual(before, after) {
		t.Errorf("a refused move changed state:\nbefore: %+v\nafter:  %+v", before, after)
	}
}

// The moved reservation's own seats are not counted twice: a user at the
// limit can still move the same number of seats.
func TestMoveLeavesTheMovedSeatsOutOfTheSeatLimit(t *testing.T) {
	f := newMoveFixture(t)
	setSeatLimit(3)
	mover := setupReservationClient(t, "mover-limit@example.com")
	mustBook(t, mover, "mover-limit@example.com", 1, f.eventID, f.tiny)
	moved := mustBook(t, mover, "mover-limit@example.com", 2, f.eventID, f.from)

	if reply := book(mover, "", 2, f.eventID, f.to, moved.Id); reply.ErrorCode != "" {
		t.Fatalf("a move at the limit was refused: %s", reply.Error)
	}
	expectSeatLimit(t, "move with one more seat", book(mover, "", 3, f.eventID, f.from, moved.Id), "3")
}

func TestMovingAnotherUsersReservationLooksLikeAnUnknownID(t *testing.T) {
	f := newMoveFixture(t)
	owner := setupReservationClient(t, "move-owner@example.com")
	other := setupReservationClient(t, "move-other@example.com")
	moved := mustBook(t, owner, "move-owner@example.com", 2, f.eventID, f.from)
	before := f.snapshot(t, owner)

	foreign := book(other, "", 2, f.eventID, f.to, moved.Id)
	unknown := book(other, "", 2, f.eventID, f.to, "UNKNOWNID1")

	if foreign.ErrorCode != errcode.ReservationNotFound {
		t.Errorf("foreign move: ErrorCode %q (%s)", foreign.ErrorCode, foreign.Error)
	}
	if foreign.ErrorCode != unknown.ErrorCode || foreign.Error != unknown.Error {
		t.Errorf("foreign %+v and unknown %+v differ", foreign, unknown)
	}
	if after := f.snapshot(t, owner); !reflect.DeepEqual(before, after) {
		t.Errorf("a foreign move changed state:\nbefore: %+v\nafter:  %+v", before, after)
	}
}

// Moves between two timeslots run alongside new bookings in both. Run with
// -race. Afterwards every timeslot must agree with the reservations.
func TestConcurrentMovesAndBookingsKeepTimeslotsConsistent(t *testing.T) {
	resetReservationState(t)
	ResetSettings()
	t.Cleanup(ResetSettings)
	first := utils.EpochNow() + 86400
	second := first + 3600
	event := EventFromJson(testjson.EventJson)
	event.Timeslots = map[utils.Epoch]model.Timeslot{first: {Size: 6}, second: {Size: 6}}
	eventID, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}

	const movers = 8
	const bookers = 8
	type owned struct {
		session crypt.Key
		id      crypt.ID
	}
	moving := make([]owned, movers)
	for i := range moving {
		email := fmt.Sprintf("race-mover-%d@example.com", i)
		session := setupReservationClient(t, email)
		moving[i] = owned{session, mustBook(t, session, email, 1+i%2, eventID, first).Id}
	}
	bookerSessions := make([]crypt.Key, bookers)
	for i := range bookerSessions {
		bookerSessions[i] = setupReservationClient(t, fmt.Sprintf("race-booker-%d@example.com", i))
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, m := range moving {
		wg.Add(1)
		go func(i int, m owned) {
			defer wg.Done()
			<-start
			for round := 0; round < 4; round++ {
				target := second
				if round%2 == 1 {
					target = first
				}
				book(m.session, "", 1+(i+round)%3, eventID, target, m.id)
			}
		}(i, m)
	}
	for i, session := range bookerSessions {
		wg.Add(1)
		go func(i int, session crypt.Key) {
			defer wg.Done()
			<-start
			slot := first
			if i%2 == 0 {
				slot = second
			}
			book(session, fmt.Sprintf("race-booker-%d@example.com", i), 1, eventID, slot, "")
		}(i, session)
	}
	close(start)
	wg.Wait()

	stored, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	sessions := append([]crypt.Key{}, bookerSessions...)
	for _, m := range moving {
		sessions = append(sessions, m.session)
	}
	total := 0
	for _, session := range sessions {
		for _, view := range GetReservationViewsBySession(session) {
			total++
			for at, slot := range stored.Timeslots {
				confirmed := countID(slot.Reservations, view.Id)
				queued := countID(slot.Queue, view.Id)
				if at != view.Timeslot {
					if confirmed+queued != 0 {
						t.Errorf("reservation %v (in %v) also has seats in %v", view.Id, view.Timeslot, at)
					}
					continue
				}
				if confirmed != view.Confirmed || confirmed+queued != view.Size {
					t.Errorf("reservation %+v has %d confirmed and %d queued seats", view, confirmed, queued)
				}
			}
		}
	}
	if total != movers+bookers {
		t.Errorf("%d reservations, want %d", total, movers+bookers)
	}
	for at, slot := range stored.Timeslots {
		if len(slot.Reservations) > slot.Size || slot.Reserved != len(slot.Reservations) {
			t.Errorf("timeslot %v: %d reserved of %d (Reserved %d)", at, len(slot.Reservations), slot.Size, slot.Reserved)
		}
		if len(slot.Queue) > 0 && len(slot.Reservations) < slot.Size {
			t.Errorf("timeslot %v has free seats and a queue: %+v", at, slot)
		}
	}
}
