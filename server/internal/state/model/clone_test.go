package model

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

func TestClientCloneCopiesMutableFields(t *testing.T) {
	orig := &Client{
		Id:          crypt.ID("c1"),
		Password:    crypt.Hash("hash"),
		CreatedDt:   utils.Epoch(1),
		ExpiresDt:   utils.Epoch(2),
		IsTemporary: true,
		Email:       "a@b.com",
		Phone:       "123",
		Role:        "guest",
		Sessions: map[crypt.Key]Session{
			crypt.Key("s1"): {Key: crypt.Key("s1"), ExpiresDt: 10, Fingerprint: crypt.FingerprintHash("fp")},
		},
		Reservations: []*Reservation{{Id: crypt.ID("r1")}},
	}

	clone := orig.Clone()

	if clone == orig {
		t.Fatalf("expected different pointer")
	}
	if clone.Id != orig.Id || clone.Email != orig.Email || clone.Role != orig.Role || clone.Password != orig.Password {
		t.Fatalf("scalar fields not copied: %+v", clone)
	}

	// mutate original mutable fields
	orig.Sessions[crypt.Key("s2")] = Session{Key: crypt.Key("s2")}
	orig.Reservations[0].Id = crypt.ID("changed")
	orig.Reservations = append(orig.Reservations, &Reservation{Id: crypt.ID("r2")})

	if _, ok := clone.Sessions[crypt.Key("s2")]; ok {
		t.Fatalf("clone sessions map shares backing data with original")
	}
	if len(clone.Reservations) != 1 {
		t.Fatalf("expected clone reservations len 1, got %d", len(clone.Reservations))
	}
	if clone.Reservations[0].Id != crypt.ID("r1") {
		t.Fatalf("expected cloned reservation id r1, got %s", clone.Reservations[0].Id)
	}
}

func TestEventCloneDeepCopiesTimeslots(t *testing.T) {
	orig := &Event{
		ID:               crypt.ID("e1"),
		Name:             "Event",
		ShortDescription: "s",
		LongDescription:  "l",
		Draft:            true,
		DtStart:          100,
		DtEnd:            200,
		StaffSlots:       2,
		Staff:            1,
		Timeslots: map[utils.Epoch]Timeslot{
			100: {Size: 5, Reserved: 1, Reservations: []crypt.ID{"r1"}, Queue: []crypt.ID{"q1"}},
		},
	}

	clone := orig.Clone()
	if clone == orig {
		t.Fatalf("expected different pointer")
	}

	orig.Timeslots[100] = Timeslot{Size: 5, Reserved: 2, Reservations: []crypt.ID{"r1", "r2"}, Queue: []crypt.ID{"q1", "q2"}}
	orig.Timeslots[200] = Timeslot{Size: 1}

	ts, ok := clone.Timeslots[100]
	if !ok {
		t.Fatalf("missing timeslot 100 in clone")
	}
	if ts.Reserved != 1 || len(ts.Reservations) != 1 || len(ts.Queue) != 1 {
		t.Fatalf("clone timeslot mutated: %+v", ts)
	}
	if _, ok := clone.Timeslots[200]; ok {
		t.Fatalf("clone timeslots map shares backing data")
	}
}
