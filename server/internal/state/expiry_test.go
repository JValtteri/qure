package state

import (
	"fmt"
	"sync"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

const testRetention utils.Epoch = 3600

func resetExpiryState(t *testing.T, retention utils.Epoch) {
	t.Helper()
	resetReservationState(t)
	resetSettingsState(t)
	current := GetSettings()
	current.RetentionSeconds = retention
	UpdateSettings(current)
}

// setupExpiryEvent stores an event with the given end and one 2-seat
// timeslot at each given start.
func setupExpiryEvent(t *testing.T, name string, start, end utils.Epoch, slots ...utils.Epoch) crypt.ID {
	t.Helper()
	event := model.Event{
		Name:      name,
		DtStart:   start,
		DtEnd:     end,
		Timeslots: map[utils.Epoch]model.Timeslot{},
	}
	for _, slot := range slots {
		event.Timeslots[slot] = model.Timeslot{Size: 2}
	}
	id, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	return id
}

func reserveForExpiry(t *testing.T, email string, eventID crypt.ID, slot utils.Epoch) model.ReservationView {
	t.Helper()
	key := setupReservationClient(t, email)
	res := MakeReservation(key, email, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 1, eventID, slot, "")
	if res.Error != "" {
		t.Fatalf("MakeReservation(%s): %s", email, res.Error)
	}
	return res
}

func TestRetentionIsSeededFromReservationOvertime(t *testing.T) {
	resetSettingsState(t)
	if got, want := GetSettings().RetentionSeconds, c.GetConfig().RESERVATION_OVERTIME; got != want {
		t.Fatalf("default retention: got %d, want %d", got, want)
	}
}

func TestExpiredReservationIsRemovedFromEveryIndex(t *testing.T) {
	resetExpiryState(t, testRetention)
	const early, late utils.Epoch = 1000, 50000
	eventID := setupExpiryEvent(t, "long", 1000, 100000, early, late)
	expired := reserveForExpiry(t, "expired@example.com", eventID, early)
	kept := reserveForExpiry(t, "kept@example.com", eventID, late)

	removed := RemoveExpired(early + testRetention + 1)

	if removed.Reservations != 1 || removed.Events != 0 {
		t.Fatalf("removed counts: %+v", removed)
	}
	if _, found := GetReservationView(expired.Id); found {
		t.Fatal("expired reservation still stored")
	}
	if _, found := GetReservationView(kept.Id); !found {
		t.Fatal("unexpired reservation was removed")
	}
	client, _ := GetClientByEmail("expired@example.com")
	if views := GetClientReservationViews(client.Id); len(views) != 0 {
		t.Fatalf("client still holds the expired reservation: %+v", views)
	}
	if indexed, found := reservations.ByEmail["expired@example.com"]; found && indexed != nil {
		t.Fatalf("email index still points at %v", indexed.Id)
	}
	event, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("event removed with only one expired reservation: %v", err)
	}
	if ids := event.Timeslots[early].Reservations; len(ids) != 0 {
		t.Fatalf("timeslot still lists the expired reservation: %v", ids)
	}
}

func TestReservationExactlyAtExpiryIsKept(t *testing.T) {
	resetExpiryState(t, testRetention)
	const slot utils.Epoch = 1000
	eventID := setupExpiryEvent(t, "boundary", 1000, 100000, slot)
	res := reserveForExpiry(t, "boundary@example.com", eventID, slot)

	if removed := RemoveExpired(slot + testRetention); removed.Reservations != 0 {
		t.Fatalf("removed at the expiry time: %+v", removed)
	}
	if _, found := GetReservationView(res.Id); !found {
		t.Fatal("reservation removed exactly at its expiry time")
	}
}

func TestExpiredEventIsRemovedWithItsReservations(t *testing.T) {
	resetExpiryState(t, testRetention)
	const slot, end utils.Epoch = 1000, 5000
	eventID := setupExpiryEvent(t, "ended", 900, end, slot)
	res := reserveForExpiry(t, "ended@example.com", eventID, slot)

	if removed := RemoveExpired(end + testRetention); removed.Events != 0 {
		t.Fatalf("event removed exactly at its expiry time: %+v", removed)
	}
	removed := RemoveExpired(end + testRetention + 1)
	if removed.Events != 1 {
		t.Fatalf("removed counts: %+v", removed)
	}
	if _, err := GetEvent(eventID, true); err == nil {
		t.Fatal("expired event still stored")
	}
	if _, found := GetReservationView(res.Id); found {
		t.Fatal("expired event's reservation still stored")
	}
}

// An event ends at the later of its end time and its last timeslot.
func TestEventEndsAtItsLastTimeslotWhenThatIsLater(t *testing.T) {
	resetExpiryState(t, testRetention)
	const end, lastSlot utils.Epoch = 2000, 9000
	eventID := setupExpiryEvent(t, "late slot", 1000, end, 1000, lastSlot)

	RemoveExpired(end + testRetention + 1)
	if _, err := GetEvent(eventID, true); err != nil {
		t.Fatal("event removed before its last timeslot expired")
	}
	RemoveExpired(lastSlot + testRetention + 1)
	if _, err := GetEvent(eventID, true); err == nil {
		t.Fatal("event kept after its last timeslot expired")
	}
}

func TestRunningMultiDayEventIsNeverRemoved(t *testing.T) {
	resetExpiryState(t, 0)
	const day utils.Epoch = 24 * 60 * 60
	const start utils.Epoch = 10 * day
	eventID := setupExpiryEvent(t, "festival", start, start+3*day, start)

	RemoveExpired(start + day)
	if _, err := GetEvent(eventID, true); err != nil {
		t.Fatal("running multi-day event was removed")
	}
}

// Expiry follows the current setting, so changing it applies to existing
// reservations and to the expiry users are shown.
func TestRetentionChangeAppliesToExistingReservations(t *testing.T) {
	resetExpiryState(t, testRetention)
	const slot utils.Epoch = 1000
	eventID := setupExpiryEvent(t, "changed", 1000, 100000, slot)
	res := reserveForExpiry(t, "changed@example.com", eventID, slot)
	if res.Expiration != slot+testRetention {
		t.Fatalf("expiration at booking: got %d, want %d", res.Expiration, slot+testRetention)
	}

	current := GetSettings()
	current.RetentionSeconds = 10
	UpdateSettings(current)

	view, _ := GetReservationView(res.Id)
	if view.Expiration != slot+10 {
		t.Fatalf("shown expiration after change: got %d, want %d", view.Expiration, slot+10)
	}
	if removed := RemoveExpired(slot + 11); removed.Reservations != 1 {
		t.Fatalf("shortened retention did not apply: %+v", removed)
	}
}

// Run with -race: bookings and cleanup passes must not race on state.
func TestReservationsMadeWhileCleanupRuns(t *testing.T) {
	resetExpiryState(t, 0)
	const slot utils.Epoch = 1000
	now := utils.EpochNow()
	eventID := setupExpiryEvent(t, "busy", 1000, now+100000, slot, now+50000)
	stale := reserveForExpiry(t, "stale@example.com", eventID, slot)

	const bookers = 8
	keys := make([]crypt.Key, bookers)
	for i := range keys {
		keys[i] = setupReservationClient(t, fmt.Sprintf("busy-%d@example.com", i))
	}
	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				RemoveExpired(now)
			}
		}
	}()
	var bookWG sync.WaitGroup
	for i, key := range keys {
		bookWG.Add(1)
		go func() {
			defer bookWG.Done()
			email := fmt.Sprintf("busy-%d@example.com", i)
			MakeReservation(key, email, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 1, eventID, now+50000, "")
		}()
	}
	bookWG.Wait()
	close(stop)
	wg.Wait()

	if _, found := GetReservationView(stale.Id); found {
		t.Fatal("stale reservation survived the cleanup passes")
	}
	event, _ := GetEvent(eventID, true)
	slotState := event.Timeslots[now+50000]
	if got := len(slotState.Reservations) + len(slotState.Queue); got != bookers {
		t.Fatalf("future timeslot holds %d seats, want %d", got, bookers)
	}
}
