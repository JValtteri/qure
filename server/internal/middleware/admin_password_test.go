package middleware

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
)

type adminPasswordFixture struct {
	adminPass        crypt.Key
	adminFingerprint string
	adminSession     crypt.Key
	user             string
	userPass         crypt.Key
	userFingerprint  string
	userSession      crypt.Key
}

func setupAdminPasswordFixture(t *testing.T) adminPasswordFixture {
	t.Helper()
	state.ResetClients()
	t.Cleanup(state.ResetClients)
	f := adminPasswordFixture{
		adminPass:        crypt.Key("admin-password"),
		adminFingerprint: "admin-print",
		user:             "target@example.com",
		userPass:         crypt.Key("old-password"),
		userFingerprint:  "0.0.0.0",
	}
	if _, err := state.NewClient("admin", "admin@example.com", f.adminPass, false); err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	adminAuth := Login(LoginRequest{"admin@example.com", f.adminPass, crypt.GenerateHash(f.adminFingerprint)})
	if !adminAuth.Authenticated {
		t.Fatal("admin login failed")
	}
	f.adminSession = adminAuth.SessionKey
	reg := Register(RegisterRequest{f.user, f.userPass, crypt.GenerateHash(f.userFingerprint)})
	if reg.Error != "" {
		t.Fatalf("Register: %v", reg.Error)
	}
	f.userSession = reg.SessionKey
	return f
}

func (f adminPasswordFixture) request(adminPass crypt.Key, newPass crypt.Key) PasswordChangeRequest {
	return PasswordChangeRequest{
		User:        f.user,
		SessionKey:  f.adminSession,
		Fingerprint: f.adminFingerprint,
		Password:    adminPass,
		NewPassword: newPass,
	}
}

func TestAdminChangeUserPassword(t *testing.T) {
	f := setupAdminPasswordFixture(t)

	resp := AdminChangeUserPassword(f.request(f.adminPass, "brand-new-password"))
	if !resp.Success || resp.Error != "" {
		t.Fatalf("got Success=%v Error=%q, want success", resp.Success, resp.Error)
	}
	if !Login(LoginRequest{f.user, "brand-new-password", crypt.GenerateHash(f.userFingerprint)}).Authenticated {
		t.Error("user cannot log in with the new password")
	}
	if Login(LoginRequest{f.user, f.userPass, crypt.GenerateHash(f.userFingerprint)}).Authenticated {
		t.Error("user can still log in with the old password")
	}
	if _, found := state.GetClientBySession(f.userSession); found {
		t.Error("user's session from before the reset is still valid")
	}
	if _, found := state.GetClientBySession(f.adminSession); !found {
		t.Error("admin's own session was ended by resetting another user's password")
	}
}

func TestAdminChangeUserPasswordWrongAdminPassword(t *testing.T) {
	f := setupAdminPasswordFixture(t)

	resp := AdminChangeUserPassword(f.request("wrong-password", "brand-new-password"))
	if resp.Success || resp.ErrorCode != errcode.AuthFailed {
		t.Fatalf("got Success=%v ErrorCode=%q, want %q", resp.Success, resp.ErrorCode, errcode.AuthFailed)
	}
	if !Login(LoginRequest{f.user, f.userPass, crypt.GenerateHash(f.userFingerprint)}).Authenticated {
		t.Error("password changed despite a failed admin confirmation")
	}
}

func TestAdminChangeUserPasswordRequiresAdmin(t *testing.T) {
	f := setupAdminPasswordFixture(t)
	other := "other@example.com"
	reg := Register(RegisterRequest{other, "other-password", crypt.GenerateHash("1.1.1.1")})

	resp := AdminChangeUserPassword(PasswordChangeRequest{
		User:        f.user,
		SessionKey:  reg.SessionKey,
		Fingerprint: "1.1.1.1",
		Password:    "other-password",
		NewPassword: "brand-new-password",
	})
	if resp.Success || resp.ErrorCode != errcode.AuthFailed {
		t.Fatalf("got Success=%v ErrorCode=%q, want %q", resp.Success, resp.ErrorCode, errcode.AuthFailed)
	}
}

func TestAdminChangeUserPasswordTooShort(t *testing.T) {
	f := setupAdminPasswordFixture(t)

	resp := AdminChangeUserPassword(f.request(f.adminPass, "short"))
	if resp.Success || resp.ErrorCode != errcode.PasswordTooShort {
		t.Fatalf("got Success=%v ErrorCode=%q, want %q", resp.Success, resp.ErrorCode, errcode.PasswordTooShort)
	}
	if !Login(LoginRequest{f.user, f.userPass, crypt.GenerateHash(f.userFingerprint)}).Authenticated {
		t.Error("password changed despite being too short")
	}
}

func TestAdminChangeUserPasswordUnknownUser(t *testing.T) {
	f := setupAdminPasswordFixture(t)
	rq := f.request(f.adminPass, "brand-new-password")
	rq.User = "missing@example.com"

	resp := AdminChangeUserPassword(rq)
	if resp.Success || resp.ErrorCode != errcode.UserNotFound {
		t.Fatalf("got Success=%v ErrorCode=%q, want %q", resp.Success, resp.ErrorCode, errcode.UserNotFound)
	}
}
