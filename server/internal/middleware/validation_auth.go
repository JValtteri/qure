package middleware

import (
	"strings"
	"unicode/utf8"
)

const (
	authValidationUserMaxLength     = 254
	authValidationPasswordMaxLength = 128
)

var authValidationAllowedRoles = map[string]struct{}{
	"guest": {},
	"user":  {},
	"staff": {},
	"admin": {},
}

// Validate applies cheap, DoS-justified caps for login requests.
// It runs on a pointer so trimmed fields are seen by the middleware function.
func (r *LoginRequest) Validate(_ string) map[string]string {
	fields := map[string]string{}
	validateAuthUser(&r.User, fields)
	validateAuthPassword("Password", string(r.Password), fields)
	return fields
}

// Validate applies cheap, DoS-justified caps for registration requests.
// It runs on a pointer so trimmed fields are seen by the middleware function.
func (r *RegisterRequest) Validate(_ string) map[string]string {
	fields := map[string]string{}
	validateAuthUser(&r.User, fields)
	validateAuthPassword("Password", string(r.Password), fields)
	return fields
}

// Validate applies cheap, DoS-justified caps for password changes.
// It runs on a pointer so trimmed fields are seen by the middleware function.
func (r *PasswordChangeRequest) Validate(_ string) map[string]string {
	fields := map[string]string{}
	validateAuthUser(&r.User, fields)
	validateAuthPassword("Password", string(r.Password), fields)
	validateAuthPassword("NewPassword", string(r.NewPassword), fields)
	return fields
}

// Validate applies cheap, DoS-justified caps for password-protected user
// management requests. All endpoints using EnhancedUserRequest share the same
// rules. It runs on a pointer so trimmed fields are seen by the middleware.
func (r *EnhancedUserRequest) Validate(_ string) map[string]string {
	fields := map[string]string{}
	validateAuthUser(&r.User, fields)
	validateAuthPassword("Password", string(r.Password), fields)
	return fields
}

// Validate applies cheap, DoS-justified caps for admin role changes.
// It runs on a pointer so trimmed fields are seen by the middleware function.
func (r *RoleChangeRequest) Validate(_ string) map[string]string {
	fields := map[string]string{}
	validateAuthUser(&r.User, fields)
	validateAuthRole(r.Role, fields)
	validateAuthPassword("Password", string(r.Password), fields)
	return fields
}

func validateAuthUser(user *string, fields map[string]string) {
	*user = strings.TrimSpace(*user)
	if *user == "" {
		fields["User"] = "required"
		return
	}
	if utf8.RuneCountInString(*user) > authValidationUserMaxLength {
		fields["User"] = "too long"
	}
}

func validateAuthPassword(field string, value string, fields map[string]string) {
	if value == "" {
		fields[field] = "required"
		return
	}
	if len(value) > authValidationPasswordMaxLength { // bytes, not runes
		fields[field] = "too long"
	}
}

func validateAuthRole(role string, fields map[string]string) {
	if role == "" {
		fields["Role"] = "required"
		return
	}
	if _, ok := authValidationAllowedRoles[role]; !ok {
		fields["Role"] = "invalid role"
	}
}
