package middleware

import (
	"strings"
	"unicode/utf8"

	"github.com/JValtteri/qure/server/internal/crypt"
)

// FieldErrors maps PascalCase request field names to a safe reason. It is the
// result of the cheap, DoS-justified request validators in this package.
type FieldErrors map[string]string

// Presence of a field in a request, for checkText.
const (
	required = true
	optional = false
)

const (
	maxIDLen         = 64
	maxUserLen       = 254
	maxPasswordBytes = 128
)

// checkText records "required" for a required empty value, and "too long"
// for a value over max runes. Values are expected to be trimmed already.
func checkText(fields FieldErrors, field string, value string, max int, isRequired bool) {
	if value == "" {
		if isRequired {
			fields[field] = "required"
		}
		return
	}
	if utf8.RuneCountInString(value) > max {
		fields[field] = "too long"
	}
}

// checkUser trims the user in place and requires it within the user cap.
func checkUser(fields FieldErrors, user *string, isRequired bool) {
	*user = strings.TrimSpace(*user)
	checkText(fields, "User", *user, maxUserLen, isRequired)
}

// checkPassword requires a password of at most maxPasswordBytes bytes.
// Passwords are capped in bytes, not runes, since that is what is hashed.
func checkPassword(fields FieldErrors, field string, password crypt.Key) {
	if password == "" {
		fields[field] = "required"
	} else if len(password) > maxPasswordBytes {
		fields[field] = "too long"
	}
}

func checkRange(fields FieldErrors, field string, value int, min int, max int) {
	if value < min || value > max {
		fields[field] = "out of range"
	}
}

func trimID(id *crypt.ID) {
	*id = crypt.ID(strings.TrimSpace(string(*id)))
}
