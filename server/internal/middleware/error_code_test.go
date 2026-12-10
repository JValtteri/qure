package middleware

import (
	"strconv"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
)

func expectCode(t *testing.T, gotCode string, wantCode string) {
	t.Helper()
	if gotCode != wantCode {
		t.Errorf("ErrorCode: expected %q, got %q", wantCode, gotCode)
	}
}

func expectMinParam(t *testing.T, params map[string]string, min int) {
	t.Helper()
	if params["min"] != strconv.Itoa(min) {
		t.Errorf("ErrorParams[min]: expected %q, got %q", strconv.Itoa(min), params["min"])
	}
}

func TestRegisterErrorCodes(t *testing.T) {
	state.ResetClients()
	print := crypt.GenerateHash("0.0.0.0")

	resp := Register(RegisterRequest{User: "a", Password: "long-enough-password", HashPrint: print})
	expectCode(t, resp.ErrorCode, errcode.UsernameTooShort)
	expectMinParam(t, resp.ErrorParams, c.GetConfig().MIN_USERNAME_LENGTH)

	resp = Register(RegisterRequest{User: "codes@example", Password: "a", HashPrint: print})
	expectCode(t, resp.ErrorCode, errcode.PasswordTooShort)
	expectMinParam(t, resp.ErrorParams, c.GetConfig().MIN_PASSWORD_LENGTH)

	resp = Register(RegisterRequest{User: "codes@example", Password: "long-enough-password", HashPrint: print})
	expectCode(t, resp.ErrorCode, "")
	if resp.ErrorParams != nil {
		t.Errorf("ErrorParams: expected nil on success, got %v", resp.ErrorParams)
	}

	resp = Register(RegisterRequest{User: "codes@example", Password: "long-enough-password", HashPrint: print})
	expectCode(t, resp.ErrorCode, errcode.RegistrationFailed)
}

func TestChangePasswordErrorCodes(t *testing.T) {
	state.ResetClients()
	print := crypt.GenerateHash("0.0.0.0")
	reg := Register(RegisterRequest{User: "pass@example", Password: "long-enough-password", HashPrint: print})

	resp := ChangePassword(PasswordChangeRequest{
		User: "pass@example", SessionKey: reg.SessionKey, Fingerprint: "0.0.0.0", HashPrint: print,
		Password: "long-enough-password", NewPassword: "a",
	})
	expectCode(t, resp.ErrorCode, errcode.PasswordTooShort)
	expectMinParam(t, resp.ErrorParams, c.GetConfig().MIN_PASSWORD_LENGTH)

	resp = ChangePassword(PasswordChangeRequest{
		User: "pass@example", SessionKey: reg.SessionKey, Fingerprint: "0.0.0.0", HashPrint: print,
		Password: "wrong-password", NewPassword: "another-long-password",
	})
	expectCode(t, resp.ErrorCode, errcode.AuthFailed)
}

func TestRemoveUserErrorCodes(t *testing.T) {
	state.ResetClients()
	print := crypt.GenerateHash("0.0.0.0")
	reg := Register(RegisterRequest{User: "remove@example", Password: "long-enough-password", HashPrint: print})

	resp := RemoveUser(EnhancedUserRequest{
		User: "remove@example", SessionKey: reg.SessionKey, Fingerprint: "0.0.0.0", HashPrint: print,
		Password: "wrong-password",
	})
	expectCode(t, resp.ErrorCode, errcode.AuthFailed)

	resp = RemoveUser(EnhancedUserRequest{
		User: "nobody@example", SessionKey: reg.SessionKey, Fingerprint: "0.0.0.0", HashPrint: print,
		Password: "long-enough-password",
	})
	expectCode(t, resp.ErrorCode, errcode.AuthFailed)
}

func TestAdminErrorCodesWithoutSession(t *testing.T) {
	state.ResetClients()
	state.ResetEvents()
	request := EventManipulationRequest{SessionKey: "no-such-session", Fingerprint: "0.0.0.0", Event: model.Event{ID: "1"}}

	expectCode(t, MakeEvent(request).ErrorCode, errcode.AuthFailed)
	expectCode(t, EditEvent(request).ErrorCode, errcode.AuthFailed)
	expectCode(t, DeleteEvent(request).ErrorCode, errcode.AuthFailed)

	roleResp := AdminChangeUserRole(RoleChangeRequest{User: "x@example", Role: "staff", SessionKey: "no-such-session"})
	expectCode(t, roleResp.ErrorCode, errcode.AuthFailed)
	removeResp := AdminRemoveUser(EnhancedUserRequest{User: "x@example", SessionKey: "no-such-session"})
	expectCode(t, removeResp.ErrorCode, errcode.AuthFailed)
}

func TestAdminErrorCodesWithAdminSession(t *testing.T) {
	state.ResetClients()
	state.ResetEvents()
	adminPass := crypt.Key("adminpass")
	if _, err := state.NewClient("admin", "admin@codes", adminPass, false); err != nil {
		t.Fatalf("creating admin: %v", err)
	}
	auth := Login(LoginRequest{User: "admin@codes", Password: adminPass, HashPrint: crypt.GenerateHash("admin-print")})
	if !auth.Authenticated {
		t.Fatalf("admin login failed: %v", auth.Error)
	}

	editResp := EditEvent(EventManipulationRequest{
		SessionKey: auth.SessionKey, Fingerprint: "admin-print", Event: model.Event{ID: "no-such-event"},
	})
	expectCode(t, editResp.ErrorCode, errcode.EventNotFound)
	deleteResp := DeleteEvent(EventManipulationRequest{
		SessionKey: auth.SessionKey, Fingerprint: "admin-print", Event: model.Event{ID: "no-such-event"},
	})
	expectCode(t, deleteResp.ErrorCode, errcode.EventNotFound)

	roleResp := AdminChangeUserRole(RoleChangeRequest{
		User: "nobody@codes", Role: "staff", SessionKey: auth.SessionKey, Fingerprint: "admin-print",
		HashPrint: crypt.GenerateHash("admin-print"), Password: adminPass,
	})
	expectCode(t, roleResp.ErrorCode, errcode.UserNotFound)
	removeResp := AdminRemoveUser(EnhancedUserRequest{
		User: "nobody@codes", SessionKey: auth.SessionKey, Fingerprint: "admin-print",
		HashPrint: crypt.GenerateHash("admin-print"), Password: adminPass,
	})
	expectCode(t, removeResp.ErrorCode, errcode.DeleteFailed)
}
