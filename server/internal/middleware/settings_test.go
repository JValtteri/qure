package middleware

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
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
		SessionKey:               admin.SessionKey,
		Fingerprint:              admin.Fingerprint,
		TimeslotIncrementMinutes: 30,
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
		SessionKey:               admin.SessionKey,
		Fingerprint:              admin.Fingerprint,
		TimeslotIncrementMinutes: 40,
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
		"staff":     staff,
		"guest":     guest,
		"anonymous": {},
	}
	for name, caller := range callers {
		t.Run(name, func(t *testing.T) {
			read := GetSystemSettings(caller)
			if read.ErrorCode != errcode.AuthFailed || read.TimeslotIncrementMinutes != 0 {
				t.Errorf("read: %+v", read)
			}
			update := UpdateSystemSettings(SettingsUpdateRequest{
				SessionKey:               caller.SessionKey,
				Fingerprint:              caller.Fingerprint,
				TimeslotIncrementMinutes: 45,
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
		value int
		valid bool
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

func TestSettingsRetentionValidation(t *testing.T) {
	const day = 24 * 60 * 60
	cases := []struct {
		value int
		valid bool
	}{
		{-1, false}, {0, true}, {3600, true}, {365 * day, true}, {365*day + 1, false},
	}
	for _, testCase := range cases {
		value := testCase.value
		request := SettingsUpdateRequest{TimeslotIncrementMinutes: 20, RetentionSeconds: &value}
		fields := request.Validate("/api/admin/settings")
		_, failed := fields["RetentionSeconds"]
		if failed == testCase.valid {
			t.Errorf("retention %d: fields %v", testCase.value, fields)
		}
	}
}

func TestSeatLimitUpdateValidation(t *testing.T) {
	cases := []struct {
		value int
		valid bool
	}{
		{-1, false}, {0, true}, {1, true}, {10000, true}, {10001, false},
	}
	for _, testCase := range cases {
		value := testCase.value
		request := SettingsUpdateRequest{TimeslotIncrementMinutes: 20, MaxSeatsPerUser: &value}
		fields := request.Validate("/api/admin/settings")
		_, failed := fields["MaxSeatsPerUser"]
		if failed == testCase.valid {
			t.Errorf("seat limit %d: fields %v", testCase.value, fields)
		}
	}
}

func TestAdminUpdatesRetention(t *testing.T) {
	resetSettingsTest(t)
	t.Cleanup(c.SetDBFileNameForTest(filepath.Join(t.TempDir(), "db.gob")))
	admin := settingsSession(t, "admin", "settings-retention@example.com")
	if got, want := GetSystemSettings(admin).RetentionSeconds, int(c.GetConfig().RESERVATION_OVERTIME); got != want {
		t.Fatalf("initial retention: got %d, want %d", got, want)
	}

	retention := 7 * 24 * 60 * 60
	updated := UpdateSystemSettings(SettingsUpdateRequest{
		SessionKey:               admin.SessionKey,
		Fingerprint:              admin.Fingerprint,
		TimeslotIncrementMinutes: 20,
		RetentionSeconds:         &retention,
	})
	if updated.ErrorCode != "" || updated.RetentionSeconds != retention {
		t.Fatalf("update: %+v", updated)
	}
	if got := state.GetSettings().RetentionSeconds; int(got) != retention {
		t.Fatalf("stored retention: got %d, want %d", got, retention)
	}

	// An update without the field keeps the stored retention.
	UpdateSystemSettings(SettingsUpdateRequest{
		SessionKey:               admin.SessionKey,
		Fingerprint:              admin.Fingerprint,
		TimeslotIncrementMinutes: 30,
	})
	if got := state.GetSettings().RetentionSeconds; int(got) != retention {
		t.Fatalf("retention after an update without it: got %d, want %d", got, retention)
	}
}

func TestPublicSettingsOmitRetention(t *testing.T) {
	resetSettingsTest(t)
	public := GetPublicSettings(AuthenticateRequest{})
	if encoded, _ := json.Marshal(public); strings.Contains(string(encoded), "Retention") {
		t.Fatalf("public settings expose retention: %s", encoded)
	}
}

func TestSeatLimitIsStoredAndPublic(t *testing.T) {
	resetSettingsTest(t)
	t.Cleanup(c.SetDBFileNameForTest(filepath.Join(t.TempDir(), "db.gob")))
	admin := settingsSession(t, "admin", "settings-seats@example.com")

	limit := 8
	updated := UpdateSystemSettings(SettingsUpdateRequest{
		SessionKey:               admin.SessionKey,
		Fingerprint:              admin.Fingerprint,
		TimeslotIncrementMinutes: 20,
		MaxSeatsPerUser:          &limit,
	})
	if updated.ErrorCode != "" || updated.MaxSeatsPerUser != 8 {
		t.Fatalf("update: %+v", updated)
	}
	if got := GetSystemSettings(admin).MaxSeatsPerUser; got != 8 {
		t.Fatalf("admin read: got %d, want 8", got)
	}
	if got := GetPublicSettings(AuthenticateRequest{}).MaxSeatsPerUser; got != 8 {
		t.Fatalf("public read: got %d, want 8", got)
	}

	// An update without the field keeps the stored seat limit.
	UpdateSystemSettings(SettingsUpdateRequest{
		SessionKey:               admin.SessionKey,
		Fingerprint:              admin.Fingerprint,
		TimeslotIncrementMinutes: 30,
	})
	if got := state.GetSettings().MaxSeatsPerUser; got != 8 {
		t.Fatalf("seat limit after an update without it: got %d, want 8", got)
	}
}

// Two administrators who change different settings at the same time both
// keep their change: neither update writes back a stale copy of the other.
func TestConcurrentPartialUpdatesKeepBothChanges(t *testing.T) {
	resetSettingsTest(t)
	t.Cleanup(c.SetDBFileNameForTest(filepath.Join(t.TempDir(), "db.gob")))
	seatAdmin := settingsSession(t, "admin", "settings-race-seats@example.com")
	retentionAdmin := settingsSession(t, "admin", "settings-race-retention@example.com")

	for round := 1; round <= 20; round++ {
		limit := round
		retention := round * 60
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			UpdateSystemSettings(SettingsUpdateRequest{
				SessionKey:               seatAdmin.SessionKey,
				Fingerprint:              seatAdmin.Fingerprint,
				TimeslotIncrementMinutes: 20,
				MaxSeatsPerUser:          &limit,
			})
		}()
		go func() {
			defer wg.Done()
			UpdateSystemSettings(SettingsUpdateRequest{
				SessionKey:               retentionAdmin.SessionKey,
				Fingerprint:              retentionAdmin.Fingerprint,
				TimeslotIncrementMinutes: 20,
				RetentionSeconds:         &retention,
			})
		}()
		wg.Wait()
		got := state.GetSettings()
		if got.MaxSeatsPerUser != limit || int(got.RetentionSeconds) != retention {
			t.Fatalf("round %d: got seat limit %d and retention %d, want %d and %d",
				round, got.MaxSeatsPerUser, got.RetentionSeconds, limit, retention)
		}
	}
}
