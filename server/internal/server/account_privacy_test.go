package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/utils"
)

var malformedEmails = []string{
	"plainaddress",
	"@example.com",
	"alice@",
	"alice@example",
	"alice@@example.com",
	"alice@exa@mple.com",
	"alice@example..com",
	"alice@.example.com",
	"alice@example.com.",
	"ali ce@example.com",
}

var wellFormedEmails = []string{
	"alice@example.com",
	"alice+qure@example.com",
	"alice.smith@mail.example.co.uk",
	"a@b.c",
}

type emailEndpoint struct {
	name    string
	handler func(http.ResponseWriter, *http.Request)
	path    string
	body    func(email string) string
}

func emailEndpoints(t *testing.T) []emailEndpoint {
	t.Helper()
	resetCookieTestState(t)
	eventID := httpOwnershipEvent(t, 2300000061, httpOwnSlot)
	return []emailEndpoint{
		{"register", registerUser, "/api/user/register", func(email string) string {
			return utils.UnloadJSON(ware.RegisterRequest{User: email, Password: cookieTestPassword})
		}},
		{"anonymous reserve", makeReservation, "/api/user/reserve", func(email string) string {
			return reserveRequest("", email, 1, eventID, "")
		}},
	}
}

func TestMalformedEmailIsAFieldErrorOnUser(t *testing.T) {
	for _, endpoint := range emailEndpoints(t) {
		for _, email := range malformedEmails {
			t.Run(endpoint.name+" "+email, func(t *testing.T) {
				response := postAuthValidation(t, endpoint.handler, endpoint.path, endpoint.body(email))
				assertAuthValidationError(t, response, map[string]string{"User": "invalid email"})
			})
		}
	}
}

func TestWellFormedEmailPassesValidation(t *testing.T) {
	for _, endpoint := range emailEndpoints(t) {
		for _, email := range wellFormedEmails {
			t.Run(endpoint.name+" "+email, func(t *testing.T) {
				response := postAuthValidation(t, endpoint.handler, endpoint.path, endpoint.body(email))
				if response.Code != http.StatusOK {
					t.Fatalf("got status %d, want %d (body: %s)", response.Code, http.StatusOK, response.Body.String())
				}
			})
		}
	}
}

// Accounts created before the email format check may have any name; login
// must not lock them out.
func TestLegacyNonEmailAccountCanLogIn(t *testing.T) {
	resetCookieTestState(t)
	cookieTestUser(t, "bob")

	response := callHandler(loginUser, "/api/user/login", loginBody("bob", cookieTestPassword))

	var auth ware.Authentication
	decodeAuthBody(t, response, &auth)
	if response.Code != http.StatusOK || !auth.Authenticated {
		t.Fatalf("legacy login: status %d, body %s", response.Code, response.Body.String())
	}
	assertIssuedSessionCookie(t, response, true)
}

// Without the format check, a non-email name is just another user name: an
// unknown one fails exactly like a wrong password.
func TestUnknownNonEmailLoginMatchesWrongPassword(t *testing.T) {
	resetCookieTestState(t)
	cookieTestUser(t, "bob")

	wrongPassword := callHandler(loginUser, "/api/user/login", loginBody("bob", "wrong-password"))
	unknown := callHandler(loginUser, "/api/user/login", loginBody("carol", cookieTestPassword))

	assertSameResponse(t, wrongPassword, unknown)
}

// The first admin account is created with the name "admin", which is not an
// email address; it must still be able to log in.
func TestFirstAdminNameCanStillLogIn(t *testing.T) {
	resetCookieTestState(t)
	setupFirstAdminUser("admin", func(_ *crypt.Key, _ int) (crypt.Key, error) {
		return cookieTestPassword, nil
	})

	response := callHandler(loginUser, "/api/user/login", loginBody("admin", cookieTestPassword))

	var auth ware.Authentication
	decodeAuthBody(t, response, &auth)
	if response.Code != http.StatusOK || !auth.Authenticated {
		t.Fatalf("first admin login: status %d, body %s", response.Code, response.Body.String())
	}
}


// assertSameResponse requires two responses to be indistinguishable to the
// caller: same status, same body and no session cookie on either.
func assertSameResponse(t *testing.T, a, b *httptest.ResponseRecorder) {
	t.Helper()
	if a.Code != b.Code || a.Body.String() != b.Body.String() {
		t.Fatalf("responses differ:\n %d %s\n %d %s", a.Code, a.Body.String(), b.Code, b.Body.String())
	}
	assertNoSessionCookie(t, a)
	assertNoSessionCookie(t, b)
}

func assertBodyDoesNotMention(t *testing.T, response *httptest.ResponseRecorder, words ...string) {
	t.Helper()
	body := strings.ToLower(response.Body.String())
	for _, word := range words {
		if strings.Contains(body, strings.ToLower(word)) {
			t.Errorf("body mentions %q: %s", word, response.Body.String())
		}
	}
}

func registerBody(email string) string {
	return utils.UnloadJSON(ware.RegisterRequest{
		User: email, Password: cookieTestPassword, Fingerprint: "0.0.0.0",
	})
}

func TestRegisterWithTakenEmailLooksLikeAnyRegistrationFailure(t *testing.T) {
	resetCookieTestState(t)
	cookieTestUser(t, "taken@example.com")

	taken := callHandler(registerUser, "/api/user/register", registerBody("taken@example.com"))

	restore := state.SetSessionKeyGeneratorForTest(func() (crypt.Key, error) {
		return "", errors.New("no entropy")
	})
	otherFailure := callHandler(registerUser, "/api/user/register", registerBody("free@example.com"))
	restore()

	assertSameResponse(t, taken, otherFailure)
	assertBodyDoesNotMention(t, taken, "taken@example.com", "taken", "unique", "exists", "registered")
	if _, found := state.GetClientByEmail("free@example.com"); found {
		t.Errorf("failed registration created an account")
	}
}

func TestAnonymousReserveWithAccountEmailLooksLikeAnyReservationFailure(t *testing.T) {
	resetCookieTestState(t)
	cookieTestUser(t, "member@example.com")
	eventID := httpOwnershipEvent(t, 2300000062, httpOwnSlot)

	taken := callHandler(makeReservation, "/api/user/reserve",
		reserveRequest("", "member@example.com", 1, eventID, ""))

	restore := state.SetSessionKeyGeneratorForTest(func() (crypt.Key, error) {
		return "", errors.New("no entropy")
	})
	otherFailure := callHandler(makeReservation, "/api/user/reserve",
		reserveRequest("", "visitor@example.com", 1, eventID, ""))
	restore()

	assertSameResponse(t, taken, otherFailure)
	assertBodyDoesNotMention(t, taken, "member@example.com", "taken", "unique", "exists", "registered")
	if made := readReservationResponse(t, taken); made.ErrorCode == "" {
		t.Fatalf("reservation with an account's email succeeded: %+v", made)
	}
}

func TestDeleteAccountErrorsDoNotConfirmTheUser(t *testing.T) {
	resetCookieTestState(t)
	key := cookieTestUser(t, "deleter@example.com")
	cookieTestUser(t, "bystander@example.com")
	deleteBody := func(user string, password crypt.Key) string {
		return utils.UnloadJSON(ware.EnhancedUserRequest{
			User: user, SessionKey: key, Fingerprint: "0.0.0.0",
			Password: password,
		})
	}

	unknown := callHandler(deleteUser, "/api/user/delete", deleteBody("nobody@example.com", cookieTestPassword))
	someoneElse := callHandler(deleteUser, "/api/user/delete", deleteBody("bystander@example.com", cookieTestPassword))
	wrongPassword := callHandler(deleteUser, "/api/user/delete", deleteBody("deleter@example.com", "wrong-password"))

	assertSameResponse(t, unknown, someoneElse)
	assertSameResponse(t, unknown, wrongPassword)
	assertBodyDoesNotMention(t, unknown, "nobody", "not found", "user_not_found")
	if _, found := state.GetClientByEmail("deleter@example.com"); !found {
		t.Fatalf("failed deletion removed the caller's account")
	}
}

func TestAdminDeleteOfUnknownUserDoesNotEchoTheUser(t *testing.T) {
	adminPass := crypt.Key("admin-password")
	adminKey := setupAuthValidationAdmin(t, "deleting-admin@example.com", adminPass)

	response := callHandler(adminDeleteUser, "/api/admin/user/delete", utils.UnloadJSON(ware.EnhancedUserRequest{
		User: "ghost@example.com", Password: adminPass, SessionKey: adminKey,
	}))

	var failed ware.SuccessResponse
	decodeAuthBody(t, response, &failed)
	if failed.Success || failed.ErrorCode == "" {
		t.Fatalf("deleting an unknown user should fail with a code, got %s", response.Body.String())
	}
	assertBodyDoesNotMention(t, response, "ghost", "not found", "user_not_found")
}
