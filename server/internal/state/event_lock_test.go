package state

import (
	"fmt"
	"sync"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

func TestConcurrentEventCRUDWithCopies(t *testing.T) {
	ResetEvents()
	t.Cleanup(ResetEvents)

	const workers = 6
	const iterations = 60
	start := make(chan struct{}, workers)
	errs := make(chan error, workers)
	var wg sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			<-start
			event := EventFromJson(testjson.EventJson)
			event.DtStart = utils.Epoch(1700000000 + worker*3600)
			id, err := CreateEvent(event)
			if err != nil {
				errs <- fmt.Errorf("CreateEvent: %v", err)
				return
			}
			for i := 0; i < iterations; i++ {
				copy, err := GetEventCopy(id, true)
				if err != nil {
					errs <- fmt.Errorf("GetEventCopy: %v", err)
					return
				}
				copy.Name = fmt.Sprintf("name-%d-%d", worker, i)
				if _, err := EditEvent(copy); err != nil {
					errs <- fmt.Errorf("EditEvent: %v", err)
					return
				}
				listed := GetEventsCopy(true)
				for _, listedEvent := range listed {
					_ = listedEvent.Clone()
				}
			}
			if !RemoveEvent(id) {
				errs <- fmt.Errorf("RemoveEvent failed for %v", id)
			}
		}(worker)
	}

	for i := 0; i < workers; i++ {
		start <- struct{}{}
	}
	wg.Wait()
	for len(errs) > 0 {
		t.Error(<-errs)
	}
	if remaining := GetEventsCopy(true); len(remaining) != 0 {
		t.Fatalf("expected no events after removal, got %d", len(remaining))
	}
}

func TestEventEditAndReservationAmendKeepConsistentTimeslots(t *testing.T) {
	eventID, res := setupEventWithReservation(t)

	var wg sync.WaitGroup
	start := make(chan struct{}, 2)
	errs := make(chan error, 2)

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 40; i++ {
			event, err := GetEventCopy(eventID, true)
			if err != nil {
				errs <- fmt.Errorf("GetEventCopy: %v", err)
				return
			}
			event.Name = fmt.Sprintf("edited-%d", i)
			if _, err := EditEvent(event); err != nil {
				errs <- fmt.Errorf("EditEvent: %v", err)
				return
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 40; i++ {
			event, err := GetEventCopy(eventID, true)
			if err != nil {
				errs <- fmt.Errorf("GetEventCopy: %v", err)
				return
			}
			slot, found := event.Timeslots[1100]
			if !found {
				errs <- fmt.Errorf("timeslot missing from event reply")
				return
			}
			if slot.Size != 4 || len(slot.Reservations) > slot.Size {
				errs <- fmt.Errorf("inconsistent timeslot: %+v", slot)
				return
			}
		}
	}()

	start <- struct{}{}
	start <- struct{}{}
	wg.Wait()

	// A reservation write applied to the same event must leave a consistent
	// timeslot behind, even while edits replace the stored event.
	amended := MakeReservation(res.Session, "event-reply@example.com", "0.0.0.0",
		crypt.GenerateHash("0.0.0.0"), 2, eventID, utils.Epoch(1100), res.Id)
	if amended.Error != "" {
		t.Fatalf("amend reservation: %s", amended.Error)
	}
	stored, err := GetEventCopy(eventID, true)
	if err != nil {
		t.Fatalf("GetEventCopy: %v", err)
	}
	slot := stored.Timeslots[1100]
	if slot.Size != 4 || slot.Reserved != len(slot.Reservations) {
		t.Fatalf("edit and reservation write left inconsistent timeslot: %+v", slot)
	}
	for _, id := range slot.Reservations {
		if _, ok := reservations.ByID[id]; !ok {
			t.Fatalf("timeslot references missing reservation %v", id)
		}
	}
	_ = model.Event{}
}
