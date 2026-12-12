package middleware

import (
	"strings"

	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

const (
	maxEventNameLen = 35
	maxShortDescLen = 40
	maxLongDescLen  = 5000
	maxTimeslots    = 100
	minSlotSize     = 0 // A timeslot with 0 seats is closed: it takes no bookings.
	maxSlotSize     = 1000
)

// Validate applies cheap, path-aware caps to event create/edit/remove requests.
// It runs on a pointer so trimmed fields are seen by the middleware function.
func (r *EventManipulationRequest) Validate(path string) FieldErrors {
	fields := FieldErrors{}
	event := &r.Event
	trimID(&event.ID)
	event.Name = strings.TrimSpace(event.Name)
	event.ShortDescription = strings.TrimSpace(event.ShortDescription)
	event.LongDescription = strings.TrimSpace(event.LongDescription)

	needsID := path == "/api/admin/edit" || path == "/api/admin/remove"
	needsName := path == "/api/admin/create" || path == "/api/admin/edit"
	checkText(fields, "ID", string(event.ID), maxIDLen, needsID)
	checkText(fields, "Name", event.Name, maxEventNameLen, needsName)
	checkText(fields, "ShortDescription", event.ShortDescription, maxShortDescLen, optional)
	checkText(fields, "LongDescription", event.LongDescription, maxLongDescLen, optional)
	checkTimeslots(fields, event.Timeslots)
	return fields
}

// Validate requires an event ID only on the endpoints whose body carries one.
// The event list endpoint accepts an empty body and must stay optional.
func (r *EventRequest) Validate(path string) FieldErrors {
	fields := FieldErrors{}
	trimID(&r.EventID)
	needsID := path == "/api/event" || path == "/api/admin/reservations" ||
		path == "/api/staff/signup" || path == "/api/staff/cancel"
	checkText(fields, "EventID", string(r.EventID), maxIDLen, needsID)
	return fields
}

func checkTimeslots(fields FieldErrors, timeslots map[utils.Epoch]model.Timeslot) {
	if len(timeslots) > maxTimeslots {
		fields["Timeslots"] = "too many"
		return
	}
	for _, timeslot := range timeslots {
		checkRange(fields, "Timeslots", timeslot.Size, minSlotSize, maxSlotSize)
	}
}
