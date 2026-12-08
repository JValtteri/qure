package middleware

import (
	"strings"
	"unicode/utf8"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

const (
	eventValidationIDMaxLength               = 64
	eventValidationNameMaxLength             = 120
	eventValidationShortDescriptionMaxLength = 280
	eventValidationLongDescriptionMaxLength  = 5000
	eventValidationTimeslotsMaxCount         = 100
	eventValidationTimeslotSizeMin           = 1
	eventValidationTimeslotSizeMax           = 1000
)

// Validate applies cheap, path-aware caps to event create/edit/remove requests.
// It runs on a pointer so trimmed fields are seen by the middleware function.
func (r *EventManipulationRequest) Validate(path string) map[string]string {
	fields := map[string]string{}
	trimEventValidationEvent(&r.Event)
	validateEventValidationCaps(&r.Event, fields)

	switch path {
	case "/api/admin/create":
		requireEventValidationName(&r.Event, fields)
	case "/api/admin/edit":
		requireEventValidationID(&r.Event, fields)
		requireEventValidationName(&r.Event, fields)
	case "/api/admin/remove":
		requireEventValidationID(&r.Event, fields)
	}
	return fields
}

// Validate requires an event ID only on the endpoints whose body carries one.
// The event list endpoint accepts an empty body and must stay optional.
func (r *EventRequest) Validate(path string) map[string]string {
	fields := map[string]string{}
	r.EventID = crypt.ID(strings.TrimSpace(string(r.EventID)))
	if eventValidationRequiresEventID(path) {
		requireEventValidationEventID(string(r.EventID), fields)
	}
	if utf8.RuneCountInString(string(r.EventID)) > eventValidationIDMaxLength {
		fields["EventID"] = "too long"
	}
	return fields
}

func eventValidationRequiresEventID(path string) bool {
	return path == "/api/event" || path == "/api/admin/reservations"
}

func trimEventValidationEvent(event *model.Event) {
	event.ID = crypt.ID(strings.TrimSpace(string(event.ID)))
	event.Name = strings.TrimSpace(event.Name)
	event.ShortDescription = strings.TrimSpace(event.ShortDescription)
	event.LongDescription = strings.TrimSpace(event.LongDescription)
}

func validateEventValidationCaps(event *model.Event, fields map[string]string) {
	if utf8.RuneCountInString(string(event.ID)) > eventValidationIDMaxLength {
		fields["ID"] = "too long"
	}
	if utf8.RuneCountInString(event.Name) > eventValidationNameMaxLength {
		fields["Name"] = "too long"
	}
	if utf8.RuneCountInString(event.ShortDescription) > eventValidationShortDescriptionMaxLength {
		fields["ShortDescription"] = "too long"
	}
	if utf8.RuneCountInString(event.LongDescription) > eventValidationLongDescriptionMaxLength {
		fields["LongDescription"] = "too long"
	}
	validateEventValidationTimeslots(event.Timeslots, fields)
}

func validateEventValidationTimeslots(timeslots map[utils.Epoch]model.Timeslot, fields map[string]string) {
	if len(timeslots) > eventValidationTimeslotsMaxCount {
		fields["Timeslots"] = "too many"
		return
	}
	for _, timeslot := range timeslots {
		if timeslot.Size < eventValidationTimeslotSizeMin || timeslot.Size > eventValidationTimeslotSizeMax {
			fields["Timeslots"] = "out of range"
			return
		}
	}
}

func requireEventValidationID(event *model.Event, fields map[string]string) {
	requireEventValidationIDValue(string(event.ID), fields)
}

func requireEventValidationIDValue(id string, fields map[string]string) {
	if strings.TrimSpace(id) == "" {
		fields["ID"] = "required"
	}
}

func requireEventValidationEventID(id string, fields map[string]string) {
	if strings.TrimSpace(id) == "" {
		fields["EventID"] = "required"
	}
}

func requireEventValidationName(event *model.Event, fields map[string]string) {
	if event.Name == "" {
		fields["Name"] = "required"
	}
}
