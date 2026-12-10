package middleware

const (
	reservePath = "/api/user/reserve"
	amendPath   = "/api/user/amend"
	cancelPath  = "/api/user/cancel"

	maxPartySize = 100
)

// Validate applies the cheap, DoS-justified reservation caps. The three
// reservation endpoints share ReserveRequest, so the path selects the rules.
// It runs on a pointer and trims fields in place before the handler uses them.
func (r *ReserveRequest) Validate(path string) FieldErrors {
	fields := FieldErrors{}
	trimID(&r.EventID)
	trimID(&r.Id)
	checkText(fields, "EventID", string(r.EventID), maxIDLen, required)
	checkText(fields, "Id", string(r.Id), maxIDLen, path == amendPath || path == cancelPath)
	checkUser(fields, &r.User, path == reservePath)
	if path == cancelPath {
		checkRange(fields, "Size", r.Size, 0, 0)
	} else {
		checkRange(fields, "Size", r.Size, 1, maxPartySize)
	}
	return fields
}
