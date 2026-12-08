package middleware

import (
	"strings"
	"unicode/utf8"

	"github.com/JValtteri/qure/server/internal/crypt"
)

const (
	reservationReservePath = "/api/user/reserve"
	reservationAmendPath   = "/api/user/amend"
	reservationCancelPath  = "/api/user/cancel"

	reservationMaxID   = 64
	reservationMaxUser = 254
	reservationMaxSize = 100
)

// Validate applies the cheap, DoS-justified reservation caps. The three
// reservation endpoints share ReserveRequest, so the path selects the rules.
// It runs on a pointer and trims fields in place before the handler uses them.
func (rq *ReserveRequest) Validate(path string) map[string]string {
	fields := map[string]string{}

	trimReservationID(&rq.EventID)
	if rq.EventID == "" {
		fields["EventID"] = "required"
	} else if reservationValueTooLong(string(rq.EventID), reservationMaxID) {
		fields["EventID"] = "too long"
	}

	trimReservationID(&rq.Id)
	if rq.Id == "" && reservationRequiresID(path) {
		fields["Id"] = "required"
	} else if rq.Id != "" && reservationValueTooLong(string(rq.Id), reservationMaxID) {
		fields["Id"] = "too long"
	}

	rq.User = strings.TrimSpace(rq.User)
	if rq.User == "" && path == reservationReservePath {
		fields["User"] = "required"
	} else if rq.User != "" && reservationValueTooLong(rq.User, reservationMaxUser) {
		fields["User"] = "too long"
	}

	if path == reservationCancelPath {
		if rq.Size != 0 {
			fields["Size"] = "out of range"
		}
	} else if rq.Size < 1 || rq.Size > reservationMaxSize {
		fields["Size"] = "out of range"
	}

	return fields
}

func reservationRequiresID(path string) bool {
	return path == reservationAmendPath || path == reservationCancelPath
}

func trimReservationID(id *crypt.ID) {
	*id = crypt.ID(strings.TrimSpace(string(*id)))
}

func reservationValueTooLong(value string, max int) bool {
	return utf8.RuneCountInString(value) > max
}
