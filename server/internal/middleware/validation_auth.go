package middleware

// FirstAdminName is the user name of the admin account the server creates on
// first start. It predates the email format check and is not an email, so
// login accepts it as an exception.
const FirstAdminName = "admin"

var allowedRoles = map[string]struct{}{
	"guest": {},
	"user":  {},
	"staff": {},
	"admin": {},
}

// Validate applies cheap, DoS-justified caps for login requests.
// It runs on a pointer so trimmed fields are seen by the middleware function.
func (r *LoginRequest) Validate(_ string) FieldErrors {
	fields := FieldErrors{}
	checkUser(fields, &r.User, required)
	if r.User != FirstAdminName {
		checkEmailFormat(fields, r.User)
	}
	checkPassword(fields, "Password", r.Password)
	return fields
}

// Validate applies cheap, DoS-justified caps for registration requests.
// It runs on a pointer so trimmed fields are seen by the middleware function.
func (r *RegisterRequest) Validate(_ string) FieldErrors {
	fields := FieldErrors{}
	checkUser(fields, &r.User, required)
	checkEmailFormat(fields, r.User)
	checkPassword(fields, "Password", r.Password)
	return fields
}

// Validate applies cheap, DoS-justified caps for password changes.
// It runs on a pointer so trimmed fields are seen by the middleware function.
func (r *PasswordChangeRequest) Validate(_ string) FieldErrors {
	fields := FieldErrors{}
	checkUser(fields, &r.User, required)
	checkPassword(fields, "Password", r.Password)
	checkPassword(fields, "NewPassword", r.NewPassword)
	return fields
}

// Validate applies cheap, DoS-justified caps for password-protected user
// management requests. All endpoints using EnhancedUserRequest share the same
// rules. It runs on a pointer so trimmed fields are seen by the middleware.
func (r *EnhancedUserRequest) Validate(_ string) FieldErrors {
	fields := FieldErrors{}
	checkUser(fields, &r.User, required)
	checkPassword(fields, "Password", r.Password)
	return fields
}

// Validate applies cheap, DoS-justified caps for admin role changes.
// It runs on a pointer so trimmed fields are seen by the middleware function.
func (r *RoleChangeRequest) Validate(_ string) FieldErrors {
	fields := FieldErrors{}
	checkUser(fields, &r.User, required)
	checkRole(fields, r.Role)
	checkPassword(fields, "Password", r.Password)
	return fields
}

func checkRole(fields FieldErrors, role string) {
	if role == "" {
		fields["Role"] = "required"
	} else if _, ok := allowedRoles[role]; !ok {
		fields["Role"] = "invalid role"
	}
}
