package server

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
)

func postBody(handler func(http.ResponseWriter, *http.Request), path string, body string, remoteAddr string) *httptest.ResponseRecorder {
	request, err := http.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	if err != nil {
		panic(err)
	}
	request.RemoteAddr = remoteAddr
	response := httptest.NewRecorder()
	handler(response, request)
	return response
}

func assertInvalidRequest(t *testing.T, response *httptest.ResponseRecorder, wantBody string) {
	t.Helper()
	if response.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusBadRequest, response.Code, response.Body.String())
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %q", got)
	}
	if got := response.Body.String(); got != wantBody {
		t.Errorf("Expected body %s, got %s", wantBody, got)
	}
}

func TestStrictDecodeRejectsUnknownField(t *testing.T) {
	body := `{"user":"alice","password":"hunter2","extra":1}`
	response := postBody(loginUser, "/api/user/login", body, "203.0.113.9:4567")
	assertInvalidRequest(t, response, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"extra":"unknown field"}}`)
}

func TestStrictDecodeRejectsFieldsForeignToEndpoint(t *testing.T) {
	cases := []struct {
		name	string
		extra	string
		want	string
	}{
		{"role", `"Role":"admin"`, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"Role":"unknown field"}}`},
		{"new password", `"newPassword":"x"`, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"NewPassword":"unknown field"}}`},
		{"event", `"Event":{"Name":"x"}`, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"Event":"unknown field"}}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			body := `{"user":"alice","password":"hunter2",` + testCase.extra + `}`
			response := postBody(loginUser, "/api/user/login", body, "203.0.113.9:4567")
			assertInvalidRequest(t, response, testCase.want)
		})
	}
}

func TestStrictDecodeRejectsTrailingToken(t *testing.T) {
	body := `{"user":"alice","password":"hunter2"}{"user":"bob"}`
	response := postBody(loginUser, "/api/user/login", body, "203.0.113.9:4567")
	assertInvalidRequest(t, response, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{}}`)
}

func TestStrictDecodeRejectsMalformedJSON(t *testing.T) {
	response := postBody(loginUser, "/api/user/login", `{"user":`, "203.0.113.9:4567")
	assertInvalidRequest(t, response, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{}}`)
}

func TestStrictDecodeMapsKnownTypeErrorField(t *testing.T) {
	response := postBody(makeReservation, "/api/user/reserve", `{"size":"big"}`, "203.0.113.9:4567")
	assertInvalidRequest(t, response, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"Size":"invalid value"}}`)
}

func TestStrictDecodeRejectsOversizedBody(t *testing.T) {
	body := `{"user":"` + strings.Repeat("a", int(c.GetConfig().REQUEST_SIZE_LIMIT)+100) + `"}`
	response := postBody(loginUser, "/api/user/login", body, "203.0.113.9:4567")
	assertInvalidRequest(t, response, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{}}`)
}

func TestEmptyBodyAllowedOnNoInputEndpoint(t *testing.T) {
	cases := []struct {
		name	string
		handler	func(http.ResponseWriter, *http.Request)
		path	string
	}{
		{"events", getEvents, "/api/events"},
		{"session auth", authenticateSession, "/api/session/auth"},
		{"logout", logoutUser, "/api/user/logout"},
		{"user list", userReservations, "/api/user/list"},
		{"admin users", getAllUsers, "/api/admin/users"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := postBody(testCase.handler, testCase.path, "", "203.0.113.9:4567")
			if response.Code != http.StatusOK {
				t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusOK, response.Code, response.Body.String())
			}
		})
	}
}

func TestEmptyBodyRejectedOnBodyRequiredEndpoint(t *testing.T) {
	response := postBody(loginUser, "/api/user/login", "", "203.0.113.9:4567")
	assertInvalidRequest(t, response, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{}}`)
}

func TestJSONBodyOnNoInputEndpointIsStrict(t *testing.T) {
	response := postBody(getEvents, "/api/events", `{"unexpected":true}`, "203.0.113.9:4567")
	assertInvalidRequest(t, response, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"unexpected":"unknown field"}}`)
}

func TestValidLowercaseBodyStillAccepted(t *testing.T) {
	response := postBody(loginUser, "/api/user/login", `{"user":"nobody@example.com","password":"secret"}`, "203.0.113.9:4567")
	if response.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d (body: %s)", http.StatusOK, response.Code, response.Body.String())
	}
}

func TestRejectedRequestLogsOneSafeLine(t *testing.T) {
	var logs bytes.Buffer
	previousWriter := log.Writer()
	previousFlags := log.Flags()
	log.SetOutput(&logs)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(previousWriter)
		log.SetFlags(previousFlags)
	})

	body := `{"user":"alice","password":"hunter2","extra":1}`
	response := postBody(loginUser, "/api/user/login", body, "203.0.113.9:4567")
	assertInvalidRequest(t, response, `{"Error":"invalid request","ErrorCode":"invalid_request","Fields":{"extra":"unknown field"}}`)

	lines := strings.Split(strings.TrimSuffix(logs.String(), "\n"), "\n")
	if len(lines) != 1 {
		t.Fatalf("Expected exactly one log line, got %d: %q", len(lines), logs.String())
	}
	for _, want := range []string{"reason=unknown field", "method=POST", "path=/api/user/login", "remote_ip=203.0.113.9", "user=alice"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("Expected log line to contain %q, got %q", want, lines[0])
		}
	}
	if strings.Contains(lines[0], "hunter2") {
		t.Errorf("Log line must not contain the password value: %q", lines[0])
	}
}

func TestRejectedRequestLogCapsUser(t *testing.T) {
	var logs bytes.Buffer
	previousWriter := log.Writer()
	previousFlags := log.Flags()
	log.SetOutput(&logs)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(previousWriter)
		log.SetFlags(previousFlags)
	})

	body := `{"user":"` + strings.Repeat("a", 2000) + `","password":"hunter2","extra":1}`
	postBody(loginUser, "/api/user/login", body, "203.0.113.9:4567")

	line := strings.TrimSuffix(logs.String(), "\n")
	if !strings.Contains(line, "user="+strings.Repeat("a", 64)+"...") {
		t.Errorf("Expected user capped at 64 runes with truncation mark, got %q", line)
	}
	if strings.Contains(line, strings.Repeat("a", 65)) {
		t.Errorf("Expected user to be capped, got %d bytes", len(line))
	}
}
