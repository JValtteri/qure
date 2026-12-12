package middleware

var allowedRoles = map[string]struct{}{
	"guest": {},
	"user":  {},
	"staff": {},
	"admin": {},
}

// Validate applies cheap, DoS-justified caps for login requests.
// It runs on a pointer so trimmed fields are seen by the middleware function.
// Login deliberately skips the email format check: accounts created before it
// (and the first admin, "admin") may have names that are not emails, and an
// unknown name fails like any other unknown user.
func (r *LoginRequest) Validate(_ string) FieldErrors {
	fields := FieldErrors{}
	checkUser(fields, &r.User, required)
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

// Validate applies cheap, DoS-justified caps for account conversion. The new
// password is optional: it is needed only while the account has its
// generated password, which the state decides.
func (r *ConvertAccountRequest) Validate(_ string) FieldErrors {
	fields := FieldErrors{}
	checkUser(fields, &r.User, required)
	if r.NewPassword != "" {
		checkPassword(fields, "NewPassword", r.NewPassword)
	}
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
