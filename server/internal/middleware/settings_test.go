package middleware

import (
	"path/filepath"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
)

// settingsSession logs in a new account with the given role.
func settingsSession(t *testing.T, role string, email string) AuthenticateRequest {
	t.Helper()
	password := crypt.Key("settings-password")
	fingerprint := "settings-print-" + role
	if _, err := state.NewClient(role, email, password, false); err != nil {
		t.Fatalf("NewClient(%s): %v", role, err)
	}
	auth := LoginWithDevice(LoginRequest{User: email, Password: password, Fingerprint: fingerprint}, "")
	if !auth.Authenticated {
		t.Fatalf("%s login failed: %v", role, auth.Error)
	}
	return AuthenticateRequest{SessionKey: auth.SessionKey, Fingerprint: fingerprint}
}

func resetSettingsTest(t *testing.T) {
	t.Helper()
	state.ResetClients()
	state.ResetSettings()
	t.Cleanup(state.ResetClients)
	t.Cleanup(state.ResetSettings)
}

func TestAdminReadsAndUpdatesSystemSettings(t *testing.T) {
	resetSettingsTest(t)
	admin := settingsSession(t, "admin", "settings-admin@example.com")

	read := GetSystemSettings(admin)
	if read.ErrorCode != "" || read.TimeslotIncrementMinutes != 20 {
		t.Fatalf("initial read: %+v", read)
	}

	updated := UpdateSystemSettings(SettingsUpdateRequest{
		SessionKey:					admin.SessionKey,
		Fingerprint:				admin.Fingerprint,
		TimeslotIncrementMinutes:	30,
	})
	if updated.ErrorCode != "" || updated.TimeslotIncrementMinutes != 30 {
		t.Fatalf("update: %+v", updated)
	}
	if got := GetSystemSettings(admin).TimeslotIncrementMinutes; got != 30 {
		t.Fatalf("read after update: got %d, want 30", got)
	}
}

func TestSettingsUpdateIsSaved(t *testing.T) {
	resetSettingsTest(t)
	filename := filepath.Join(t.TempDir(), "db.gob")
	t.Cleanup(c.SetDBFileNameForTest(filename))
	admin := settingsSession(t, "admin", "settings-save@example.com")

	UpdateSystemSettings(SettingsUpdateRequest{
		SessionKey:					admin.SessionKey,
		Fingerprint:				admin.Fingerprint,
		TimeslotIncrementMinutes:	40,
	})
	state.ResetSettings()
	state.Load(filename)

	if got := state.GetSettings().TimeslotIncrementMinutes; got != 40 {
		t.Fatalf("increment after reload: got %d, want 40", got)
	}
}

func TestSystemSettingsRejectNonAdmins(t *testing.T) {
	resetSettingsTest(t)
	staff := settingsSession(t, "staff", "settings-staff@example.com")
	guest := settingsSession(t, "guest", "settings-guest@example.com")
	callers := map[string]AuthenticateRequest{
		"staff":		staff,
		"guest":		guest,
		"anonymous":	{},
	}
	for name, caller := range callers {
		t.Run(name, func(t *testing.T) {
			read := GetSystemSettings(caller)
			if read.ErrorCode != errcode.AuthFailed || read.TimeslotIncrementMinutes != 0 {
				t.Errorf("read: %+v", read)
			}
			update := UpdateSystemSettings(SettingsUpdateRequest{
				SessionKey:					caller.SessionKey,
				Fingerprint:				caller.Fingerprint,
				TimeslotIncrementMinutes:	45,
			})
			if update.ErrorCode != errcode.AuthFailed {
				t.Errorf("update: %+v", update)
			}
		})
	}
	if got := state.GetSettings().TimeslotIncrementMinutes; got != 20 {
		t.Fatalf("a rejected update changed the settings: %d", got)
	}
}

func TestPublicSettingsNeedNoSession(t *testing.T) {
	resetSettingsTest(t)
	state.UpdateSettings(model.SystemSettings{TimeslotIncrementMinutes: 25})
	if got := GetPublicSettings(AuthenticateRequest{}).TimeslotIncrementMinutes; got != 25 {
		t.Fatalf("public increment: got %d, want 25", got)
	}
}

func TestSettingsUpdateValidation(t *testing.T) {
	cases := []struct {
		value	int
		valid	bool
	}{
		{0, false}, {1, true}, {720, true}, {721, false}, {-5, false},
	}
	for _, testCase := range cases {
		request := SettingsUpdateRequest{TimeslotIncrementMinutes: testCase.value}
		fields := request.Validate("/api/admin/settings")
		_, failed := fields["TimeslotIncrementMinutes"]
		if failed == testCase.valid {
			t.Errorf("increment %d: fields %v", testCase.value, fields)
		}
	}
}
