package middleware

import (
	"strings"
	"unicode"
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

// checkEmailFormat requires a plausible email address in a User already
// checked by checkUser. A missing or too long value keeps that reason.
func checkEmailFormat(fields FieldErrors, user string) {
	if _, failed := fields["User"]; failed || user == "" {
		return
	}
	if !plausibleEmail(user) {
		fields["User"] = "invalid email"
	}
}

// plausibleEmail is a practical email check, not RFC 5322: one "@", a local
// part of 1 to 64 characters, and a domain of at least two non-empty
// dot-separated labels. Whitespace and control characters are not allowed.
// Plus-addressing and subdomains pass.
func plausibleEmail(email string) bool {
	local, domain, found := strings.Cut(email, "@")
	if !found || strings.Contains(domain, "@") {
		return false
	}
	if local == "" || utf8.RuneCountInString(local) > 64 || len(domain) > 253 {
		return false
	}
	if strings.IndexFunc(email, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) >= 0 {
		return false
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if label == "" {
			return false
		}
	}
	return true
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
