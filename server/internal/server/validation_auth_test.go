package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/utils"
)

func assertAuthValidationError(t *testing.T, response *httptest.ResponseRecorder, want map[string]string) {
	t.Helper()
	if response.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusBadRequest, response.Code, response.Body.String())
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %q", got)
	}
	var body invalidRequestResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("Invalid error body %q: %v", response.Body.String(), err)
	}
	if body.Error != "invalid request" {
		t.Errorf("Expected error %q, got %q", "invalid request", body.Error)
	}
	if len(body.Fields) != len(want) {
		t.Fatalf("Expected fields %v, got %v", want, body.Fields)
	}
	for field, reason := range want {
		if body.Fields[field] != reason {
			t.Errorf("Expected field %q reason %q, got %q (all fields: %v)", field, reason, body.Fields[field], body.Fields)
		}
	}
}

func postAuthValidation(t *testing.T, handler func(http.ResponseWriter, *http.Request), path string, body string) *httptest.ResponseRecorder {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	response := httptest.NewRecorder()
	handler(response, request)
	return response
}

func decodeAuthBody(t *testing.T, response *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.Unmarshal(response.Body.Bytes(), dst); err != nil {
		t.Fatalf("Invalid response body %q: %v", response.Body.String(), err)
	}
}

func setupAuthValidationUser(t *testing.T, email string, password crypt.Key) crypt.Key {
	t.Helper()
	state.ResetClients()
	t.Cleanup(func() { state.ResetClients() })
	if _, err := state.NewClient("guest", email, password, false); err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client, found := state.GetClientByEmail(email)
	if !found {
		t.Fatalf("test client not found")
	}
	sessinHash := crypt.HashFingerprint("")
	sessionKey, err := state.AddSession(client.Id, "guest", email, false, sessinHash)
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	return sessionKey
}

func setupAuthValidationAdmin(t *testing.T, adminEmail string, adminPassword crypt.Key) crypt.Key {
	t.Helper()
	state.ResetClients()
	t.Cleanup(func() { state.ResetClients() })
	if _, err := state.NewClient("admin", adminEmail, adminPassword, false); err != nil {
		t.Fatalf("NewClient admin: %v", err)
	}
	client, found := state.GetClientByEmail(adminEmail)
	if !found {
		t.Fatalf("admin client not found")
	}
	sessinHash := crypt.HashFingerprint("")
	sessionKey, err := state.AddSession(client.Id, "admin", adminEmail, false, sessinHash)
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	return sessionKey
}

func TestLoginValidationRejectsBadFields(t *testing.T) {
	tooLongUser := strings.Repeat("u", 255)
	tooLongPassword := strings.Repeat("p", 129)

	cases := []struct {
		name string
		body string
		want map[string]string
	}{
		{"missing user", utils.UnloadJSON(ware.LoginRequest{Password: "secret"}), map[string]string{"User": "required"}},
		{"blank user", utils.UnloadJSON(ware.LoginRequest{User: "   ", Password: "secret"}), map[string]string{"User": "required"}},
		{"overlong user", utils.UnloadJSON(ware.LoginRequest{User: tooLongUser, Password: "secret"}), map[string]string{"User": "too long"}},
		{"missing password", utils.UnloadJSON(ware.LoginRequest{User: "alice@example.com"}), map[string]string{"Password": "required"}},
		{"overlong password", utils.UnloadJSON(ware.LoginRequest{User: "alice@example.com", Password: crypt.Key(tooLongPassword)}), map[string]string{"Password": "too long"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := postAuthValidation(t, loginUser, "/api/user/login", tc.body)
			assertAuthValidationError(t, response, tc.want)
		})
	}
}

func TestLoginValidationTrimsUserAndAllowsValidRequest(t *testing.T) {
	email := "trimlogin@example.com"
	password := crypt.Key("password")
	setupAuthValidationUser(t, email, password)

	response := postAuthValidation(t, loginUser, "/api/user/login", utils.UnloadJSON(ware.LoginRequest{
		User:     "  " + email + "  ",
		Password: password,
	}))
	if response.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusOK, response.Code, response.Body.String())
	}
	var auth ware.Authentication
	decodeAuthBody(t, response, &auth)
	if !auth.Authenticated {
		t.Fatalf("expected authenticated login after trimming, got %+v", auth)
	}
	if auth.User != email {
		t.Fatalf("expected trimmed user %q, got %q", email, auth.User)
	}
}

func TestRegisterValidationRejectsBadFields(t *testing.T) {
	tooLongUser := strings.Repeat("u", 255)
	tooLongPassword := strings.Repeat("p", 129)

	cases := []struct {
		name string
		body string
		want map[string]string
	}{
		{"missing user", utils.UnloadJSON(ware.RegisterRequest{Password: "password123"}), map[string]string{"User": "required"}},
		{"blank user", utils.UnloadJSON(ware.RegisterRequest{User: " \t ", Password: "password123"}), map[string]string{"User": "required"}},
		{"overlong user", utils.UnloadJSON(ware.RegisterRequest{User: tooLongUser, Password: "password123"}), map[string]string{"User": "too long"}},
		{"missing password", utils.UnloadJSON(ware.RegisterRequest{User: "new@example.com"}), map[string]string{"Password": "required"}},
		{"overlong password", utils.UnloadJSON(ware.RegisterRequest{User: "new@example.com", Password: crypt.Key(tooLongPassword)}), map[string]string{"Password": "too long"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state.ResetClients()
			response := postAuthValidation(t, registerUser, "/api/user/register", tc.body)
			assertAuthValidationError(t, response, tc.want)
		})
	}
}

func TestRegisterValidationTrimsUserAndRejectsInvalidBeforeMutation(t *testing.T) {
	state.ResetClients()
	t.Cleanup(func() { state.ResetClients() })

	// invalid: overlong password must not create user
	response := postAuthValidation(t, registerUser, "/api/user/register", utils.UnloadJSON(ware.RegisterRequest{
		User:     "toolongpass@example.com",
		Password: crypt.Key(strings.Repeat("p", 129)),
	}))
	assertAuthValidationError(t, response, map[string]string{"Password": "too long"})
	if _, found := state.GetClientByEmail("toolongpass@example.com"); found {
		t.Fatalf("invalid register must not create user")
	}

	// valid with surrounding whitespace: trims and creates
	response = postAuthValidation(t, registerUser, "/api/user/register", utils.UnloadJSON(ware.RegisterRequest{
		User:     "  trimregister@example.com  ",
		Password: crypt.Key("password123"),
	}))
	if response.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusOK, response.Code, response.Body.String())
	}
	var reg ware.RegistrationResponse
	decodeAuthBody(t, response, &reg)
	if reg.Error != "" {
		t.Fatalf("expected successful register, got %+v", reg)
	}
	if _, found := state.GetClientByEmail("trimregister@example.com"); !found {
		t.Fatalf("expected trimmed user to be stored")
	}
	if _, found := state.GetClientByEmail("  trimregister@example.com  "); found {
		t.Fatalf("untrimmed user key must not be stored")
	}
}

func TestChangePasswordValidationRejectsBadFields(t *testing.T) {
	tooLongUser := strings.Repeat("u", 255)
	tooLong := strings.Repeat("p", 129)
	base := ware.PasswordChangeRequest{User: "alice@example.com", Password: "oldpass123", NewPassword: "newpass123"}

	cases := []struct {
		name string
		req  ware.PasswordChangeRequest
		want map[string]string
	}{
		{"missing user", ware.PasswordChangeRequest{Password: base.Password, NewPassword: base.NewPassword}, map[string]string{"User": "required"}},
		{"blank user", ware.PasswordChangeRequest{User: " ", Password: base.Password, NewPassword: base.NewPassword}, map[string]string{"User": "required"}},
		{"overlong user", ware.PasswordChangeRequest{User: tooLongUser, Password: base.Password, NewPassword: base.NewPassword}, map[string]string{"User": "too long"}},
		{"missing password", ware.PasswordChangeRequest{User: base.User, NewPassword: base.NewPassword}, map[string]string{"Password": "required"}},
		{"overlong password", ware.PasswordChangeRequest{User: base.User, Password: crypt.Key(tooLong), NewPassword: base.NewPassword}, map[string]string{"Password": "too long"}},
		{"missing new password", ware.PasswordChangeRequest{User: base.User, Password: base.Password}, map[string]string{"NewPassword": "required"}},
		{"overlong new password", ware.PasswordChangeRequest{User: base.User, Password: base.Password, NewPassword: crypt.Key(tooLong)}, map[string]string{"NewPassword": "too long"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := postAuthValidation(t, changePassword, "/api/user/change", utils.UnloadJSON(tc.req))
			assertAuthValidationError(t, response, tc.want)
		})
	}
}

func TestChangePasswordValidationTrimsUserAndRejectsOverlongBeforeMutation(t *testing.T) {
	email := "changepw@example.com"
	oldPass := crypt.Key("oldpassword")
	newPass := crypt.Key("newpassword")
	sessionKey := setupAuthValidationUser(t, email, oldPass)

	// overlong new password should be rejected at validation (no mutation)
	response := postAuthValidation(t, changePassword, "/api/user/change", utils.UnloadJSON(ware.PasswordChangeRequest{
		User:        "  " + email + "  ",
		Password:    oldPass,
		NewPassword: crypt.Key(strings.Repeat("n", 129)),
		SessionKey:  sessionKey,
	}))
	assertAuthValidationError(t, response, map[string]string{"NewPassword": "too long"})

	// old password still works
	loginResp := postAuthValidation(t, loginUser, "/api/user/login", utils.UnloadJSON(ware.LoginRequest{User: email, Password: oldPass}))
	var auth ware.Authentication
	decodeAuthBody(t, loginResp, &auth)
	if !auth.Authenticated {
		t.Fatalf("password should not have changed after invalid request: %+v", auth)
	}

	// valid trimmed request works
	response = postAuthValidation(t, changePassword, "/api/user/change", utils.UnloadJSON(ware.PasswordChangeRequest{
		User:        "  " + email + "  ",
		Password:    oldPass,
		NewPassword: newPass,
		SessionKey:  sessionKey,
	}))
	if response.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusOK, response.Code, response.Body.String())
	}
	var changed ware.PasswordChangeResponse
	decodeAuthBody(t, response, &changed)
	if !changed.Success {
		t.Fatalf("expected password change success, got %+v", changed)
	}
	loginResp = postAuthValidation(t, loginUser, "/api/user/login", utils.UnloadJSON(ware.LoginRequest{User: email, Password: newPass}))
	decodeAuthBody(t, loginResp, &auth)
	if !auth.Authenticated {
		t.Fatalf("new password should work after trimmed valid request: %+v", auth)
	}
}

func TestEnhancedUserValidationRejectsBadFieldsForAllPaths(t *testing.T) {
	tooLongUser := strings.Repeat("u", 255)
	tooLongPassword := strings.Repeat("p", 129)

	type ep struct {
		name    string
		handler func(http.ResponseWriter, *http.Request)
		path    string
	}
	endpoints := []ep{
		{"deleteUser", deleteUser, "/api/user/delete"},
		{"adminDeleteUser", adminDeleteUser, "/api/admin/user/delete"},
		{"adminUserReservations", adminUserReservations, "/api/admin/user/list"},
	}

	cases := []struct {
		name string
		req  ware.EnhancedUserRequest
		want map[string]string
	}{
		{"missing user", ware.EnhancedUserRequest{Password: "password"}, map[string]string{"User": "required"}},
		{"blank user", ware.EnhancedUserRequest{User: "   ", Password: "password"}, map[string]string{"User": "required"}},
		{"overlong user", ware.EnhancedUserRequest{User: tooLongUser, Password: "password"}, map[string]string{"User": "too long"}},
		{"missing password", ware.EnhancedUserRequest{User: "alice@example.com"}, map[string]string{"Password": "required"}},
		{"overlong password", ware.EnhancedUserRequest{User: "alice@example.com", Password: crypt.Key(tooLongPassword)}, map[string]string{"Password": "too long"}},
	}

	for _, endpoint := range endpoints {
		for _, tc := range cases {
			t.Run(endpoint.name+"/"+tc.name, func(t *testing.T) {
				response := postAuthValidation(t, endpoint.handler, endpoint.path, utils.UnloadJSON(tc.req))
				assertAuthValidationError(t, response, tc.want)
			})
		}
	}
}

func TestEnhancedUserValidationTrimsUserAndBlocksMutationOnInvalid(t *testing.T) {
	state.ResetClients()
	t.Cleanup(func() { state.ResetClients() })

	// setup user
	email := "delete@example.com"
	pass := crypt.Key("password123")
	if _, err := state.NewClient("guest", email, pass, false); err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client, _ := state.GetClientByEmail(email)
	sessinHash := crypt.HashFingerprint("")
	sessionKey, err := state.AddSession(client.Id, "guest", email, false, sessinHash)
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	// overlong password should be rejected before auth/mutation
	response := postAuthValidation(t, deleteUser, "/api/user/delete", utils.UnloadJSON(ware.EnhancedUserRequest{
		User:       "  " + email + "  ",
		Password:   crypt.Key(strings.Repeat("p", 129)),
		SessionKey: sessionKey,
	}))
	assertAuthValidationError(t, response, map[string]string{"Password": "too long"})
	if _, found := state.GetClientByEmail(email); !found {
		t.Fatalf("invalid request must not delete user")
	}

	// valid trimmed request deletes
	response = postAuthValidation(t, deleteUser, "/api/user/delete", utils.UnloadJSON(ware.EnhancedUserRequest{
		User:       "  " + email + "  ",
		Password:   pass,
		SessionKey: sessionKey,
	}))
	if response.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusOK, response.Code, response.Body.String())
	}
	var ok ware.SuccessResponse
	decodeAuthBody(t, response, &ok)
	if !ok.Success {
		t.Fatalf("expected delete success, got %+v", ok)
	}
	if _, found := state.GetClientByEmail(email); found {
		t.Fatalf("user should be deleted")
	}
}

func TestAdminDeleteUserValidationTrimsUser(t *testing.T) {
	adminPass := crypt.Key("adminpassword123")
	adminKey := setupAuthValidationAdmin(t, "admin-trim@example.com", adminPass)
	// create target
	if _, err := state.NewClient("guest", "target@example.com", crypt.Key("password123"), false); err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	response := postAuthValidation(t, adminDeleteUser, "/api/admin/user/delete", utils.UnloadJSON(ware.EnhancedUserRequest{
		User:       "  target@example.com  ",
		Password:   adminPass,
		SessionKey: adminKey,
	}))
	if response.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusOK, response.Code, response.Body.String())
	}
	var ok ware.SuccessResponse
	decodeAuthBody(t, response, &ok)
	if !ok.Success {
		t.Fatalf("expected admin delete success, got %+v", ok)
	}
	if _, found := state.GetClientByEmail("target@example.com"); found {
		t.Fatalf("target should be deleted")
	}
}

func TestRoleChangeValidationRejectsBadFields(t *testing.T) {
	tooLongUser := strings.Repeat("u", 255)
	tooLongPassword := strings.Repeat("p", 129)

	cases := []struct {
		name string
		req  ware.RoleChangeRequest
		want map[string]string
	}{
		{"missing user", ware.RoleChangeRequest{Role: "admin", Password: "password"}, map[string]string{"User": "required"}},
		{"blank user", ware.RoleChangeRequest{User: " ", Role: "admin", Password: "password"}, map[string]string{"User": "required"}},
		{"overlong user", ware.RoleChangeRequest{User: tooLongUser, Role: "admin", Password: "password"}, map[string]string{"User": "too long"}},
		{"missing role", ware.RoleChangeRequest{User: "target@example.com", Password: "password"}, map[string]string{"Role": "required"}},
		{"invalid role", ware.RoleChangeRequest{User: "target@example.com", Role: "superuser", Password: "password"}, map[string]string{"Role": "invalid role"}},
		{"missing password", ware.RoleChangeRequest{User: "target@example.com", Role: "admin"}, map[string]string{"Password": "required"}},
		{"overlong password", ware.RoleChangeRequest{User: "target@example.com", Role: "admin", Password: crypt.Key(tooLongPassword)}, map[string]string{"Password": "too long"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := postAuthValidation(t, adminChangeUserRole, "/api/admin/user/role", utils.UnloadJSON(tc.req))
			assertAuthValidationError(t, response, tc.want)
		})
	}
}

func TestRoleChangeValidationTrimsUserAndAcceptsAllowedRoles(t *testing.T) {
	adminPass := crypt.Key("adminpassword123")
	adminKey := setupAuthValidationAdmin(t, "admin-role@example.com", adminPass)
	// target
	if _, err := state.NewClient("guest", "roletarget@example.com", crypt.Key("password123"), false); err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// invalid role must not mutate
	response := postAuthValidation(t, adminChangeUserRole, "/api/admin/user/role", utils.UnloadJSON(ware.RoleChangeRequest{
		User:       "  roletarget@example.com  ",
		Role:       "owner",
		Password:   adminPass,
		SessionKey: adminKey,
	}))
	assertAuthValidationError(t, response, map[string]string{"Role": "invalid role"})
	client, _ := state.GetClientByEmail("roletarget@example.com")
	if client.Role != "guest" {
		t.Fatalf("role should not change on invalid request, got %q", client.Role)
	}

	// allowed roles per compat (admin/staff/guest/user)
	for _, role := range []string{"admin", "staff", "user", "guest"} {
		response = postAuthValidation(t, adminChangeUserRole, "/api/admin/user/role", utils.UnloadJSON(ware.RoleChangeRequest{
			User:       "  roletarget@example.com  ",
			Role:       role,
			Password:   adminPass,
			SessionKey: adminKey,
		}))
		if response.Code != http.StatusOK {
			t.Fatalf("role %s: expected status %d, got %d (body: %s)", role, http.StatusOK, response.Code, response.Body.String())
		}
		var ok ware.SuccessResponse
		decodeAuthBody(t, response, &ok)
		if !ok.Success {
			t.Fatalf("role %s: expected success, got %+v", role, ok)
		}
		client, _ = state.GetClientByEmail("roletarget@example.com")
		if client.Role != role {
			t.Fatalf("role %s: expected stored role %q, got %q", role, role, client.Role)
		}
	}
}

func TestPasswordCapCountsBytesNotRunes(t *testing.T) {
	// 100 two-byte runes: under 128 runes but over 128 bytes.
	multiByte := crypt.Key(strings.Repeat("\u00e4", 100))
	body := utils.UnloadJSON(ware.LoginRequest{User: "alice@example.com", Password: multiByte})
	response := postAuthValidation(t, loginUser, "/api/user/login", body)
	assertAuthValidationError(t, response, map[string]string{"Password": "too long"})
}
