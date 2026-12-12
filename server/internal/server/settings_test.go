package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state"
)

const settingsTestPassword = "settings-password"

// settingsSessionCookie logs in a new account with the given role through
// the login endpoint and returns its session cookie.
func settingsSessionCookie(t *testing.T, mux *http.ServeMux, role string, email string) *http.Cookie {
	t.Helper()
	if _, err := state.NewClient(role, email, crypt.Key(settingsTestPassword), false); err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	body := `{"User":"` + email + `","Password":"` + settingsTestPassword + `"}`
	response := serveSettings(mux, http.MethodPost, "/api/user/login", body, nil)
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == hostSessionCookie && cookie.Value != "" {
			return cookie
		}
	}
	t.Fatalf("%s login set no session cookie: %s", role, response.Body.String())
	return nil
}

func serveSettings(mux *http.ServeMux, method string, path string, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if cookie != nil {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

func newSettingsMux(t *testing.T) *http.ServeMux {
	t.Helper()
	state.ResetClients()
	state.ResetSettings()
	t.Cleanup(state.ResetClients)
	t.Cleanup(state.ResetSettings)
	t.Cleanup(c.SetDBFileNameForTest(filepath.Join(t.TempDir(), "db.gob")))
	mux := http.NewServeMux()
	setupHandlers(mux)
	return mux
}

func TestAdminUpdatesSettingsOverHTTP(t *testing.T) {
	mux := newSettingsMux(t)
	admin := settingsSessionCookie(t, mux, "admin", "http-settings-admin@example.com")

	update := serveSettings(mux, http.MethodPut, "/api/admin/settings", `{"TimeslotIncrementMinutes":15,"MaxSeatsPerUser":6}`, admin)
	if update.Code != http.StatusOK || update.Body.String() != `{"RetentionSeconds":3600,"TimeslotIncrementMinutes":15,"MaxSeatsPerUser":6,"Error":""}` {
		t.Fatalf("update: %d %s", update.Code, update.Body.String())
	}
	read := serveSettings(mux, http.MethodPost, "/api/admin/settings", "", admin)
	if read.Body.String() != `{"RetentionSeconds":3600,"TimeslotIncrementMinutes":15,"MaxSeatsPerUser":6,"Error":""}` {
		t.Fatalf("admin read: %s", read.Body.String())
	}
	public := serveSettings(mux, http.MethodPost, "/api/settings", "", nil)
	if public.Body.String() != `{"TimeslotIncrementMinutes":15,"MaxSeatsPerUser":6}` {
		t.Fatalf("public read: %s", public.Body.String())
	}
}

func TestStaffCannotUseAdminSettingsOverHTTP(t *testing.T) {
	mux := newSettingsMux(t)
	staff := settingsSessionCookie(t, mux, "staff", "http-settings-staff@example.com")

	update := serveSettings(mux, http.MethodPut, "/api/admin/settings", `{"TimeslotIncrementMinutes":15}`, staff)
	if !strings.Contains(update.Body.String(), `"ErrorCode":"auth_failed"`) {
		t.Fatalf("staff update: %s", update.Body.String())
	}
	read := serveSettings(mux, http.MethodPost, "/api/admin/settings", "", staff)
	if !strings.Contains(read.Body.String(), `"ErrorCode":"auth_failed"`) {
		t.Fatalf("staff read: %s", read.Body.String())
	}
	if got := state.GetSettings().TimeslotIncrementMinutes; got != 20 {
		t.Fatalf("staff changed the increment to %d", got)
	}
}

func TestSettingsUpdateRejectsOutOfRangeIncrement(t *testing.T) {
	mux := newSettingsMux(t)
	admin := settingsSessionCookie(t, mux, "admin", "http-settings-range@example.com")

	for _, body := range []string{`{"TimeslotIncrementMinutes":0}`, `{"TimeslotIncrementMinutes":721}`} {
		response := serveSettings(mux, http.MethodPut, "/api/admin/settings", body, admin)
		assertInvalidRequest(t, response,
			`{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"TimeslotIncrementMinutes":"out of range"}}`)
	}
	if got := state.GetSettings().TimeslotIncrementMinutes; got != 20 {
		t.Fatalf("a rejected update changed the increment to %d", got)
	}
}

func TestAdminUpdatesRetentionOverHTTP(t *testing.T) {
	mux := newSettingsMux(t)
	admin := settingsSessionCookie(t, mux, "admin", "http-settings-retention@example.com")

	update := serveSettings(mux, http.MethodPut, "/api/admin/settings",
		`{"TimeslotIncrementMinutes":20,"RetentionSeconds":86400}`, admin)
	if update.Code != http.StatusOK || update.Body.String() != `{"RetentionSeconds":86400,"TimeslotIncrementMinutes":20,"MaxSeatsPerUser":0,"Error":""}` {
		t.Fatalf("update: %d %s", update.Code, update.Body.String())
	}
	response := serveSettings(mux, http.MethodPut, "/api/admin/settings",
		`{"TimeslotIncrementMinutes":20,"RetentionSeconds":-1}`, admin)
	assertInvalidRequest(t, response,
		`{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"RetentionSeconds":"out of range"}}`)
	if got := state.GetSettings().RetentionSeconds; got != 86400 {
		t.Fatalf("a rejected update changed the retention to %d", got)
	}
}

func TestSettingsUpdateRejectsOutOfRangeSeatLimit(t *testing.T) {
	mux := newSettingsMux(t)
	admin := settingsSessionCookie(t, mux, "admin", "http-settings-seats@example.com")

	for _, body := range []string{
		`{"TimeslotIncrementMinutes":20,"MaxSeatsPerUser":-1}`,
		`{"TimeslotIncrementMinutes":20,"MaxSeatsPerUser":10001}`,
	} {
		response := serveSettings(mux, http.MethodPut, "/api/admin/settings", body, admin)
		assertInvalidRequest(t, response,
			`{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"MaxSeatsPerUser":"out of range"}}`)
	}
	if got := state.GetSettings().MaxSeatsPerUser; got != 0 {
		t.Fatalf("a rejected update changed the seat limit to %d", got)
	}
}
