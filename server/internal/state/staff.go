package state

import (
	"errors"
	"slices"

	"github.com/JValtteri/qure/server/internal/crypt"
)

// ErrStaffFull identifies a staff sign-up to an event with no free staff slots.
var ErrStaffFull = errors.New("staff slots full")

// StaffSignup signs the client up as staff for the event, or cancels the
// sign-up when signUp is false. Both are idempotent. It returns the event's
// staff count after the change. Middleware must check the caller is staff.
func StaffSignup(eventID crypt.ID, clientID crypt.ID, signUp bool) (int, error) {
	eventsMu.Lock()
	defer eventsMu.Unlock()

	event, ok := events[eventID]
	if !ok {
		return 0, ErrEventNotFound
	}
	signedUp := event.HasStaffMember(clientID)
	switch {
	case signUp && !signedUp:
		if len(event.StaffMembers) >= event.StaffSlots {
			return len(event.StaffMembers), ErrStaffFull
		}
		event.StaffMembers = append(slices.Clone(event.StaffMembers), clientID)
	case !signUp && signedUp:
		event.StaffMembers = slices.DeleteFunc(slices.Clone(event.StaffMembers), func(id crypt.ID) bool {
			return id == clientID
		})
	}
	event.Staff = len(event.StaffMembers)
	events[eventID] = event
	return event.Staff, nil
}

// removeStaffMemberFromAllEventsLocked requires eventsMu write lock.
func removeStaffMemberFromAllEventsLocked(clientID crypt.ID) {
	for id, event := range events {
		if !event.HasStaffMember(clientID) {
			continue
		}
		event.StaffMembers = slices.DeleteFunc(slices.Clone(event.StaffMembers), func(member crypt.ID) bool {
			return member == clientID
		})
		event.Staff = len(event.StaffMembers)
		events[id] = event
	}
}
