package server

import (
	"strings"
	"testing"
	"time"

	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/throttle"
)

type throttledLoginClock struct{ now time.Time }

func (c *throttledLoginClock) Now() time.Time { return c.now }

func useThrottledLoginTestThrottle(t *testing.T) {
	t.Helper()
	clock := &throttledLoginClock{now: time.Unix(3_000_000, 0)}
	t.Cleanup(ware.SetLoginThrottleForTest(throttle.New(throttle.Settings{
		MaxFailures: 2,
		BaseBackoff: 90 * time.Second,
		MaxBackoff:  300 * time.Second,
		MaxEntries:  100,
	}, clock.Now)))
}

// A throttled login, even with the right password, gets the distinct code
// and retry time, sets no cookie, and reads the same for an unknown email.
func TestThrottledLoginOverHTTP(t *testing.T) {
	resetCookieTestState(t)
	useThrottledLoginTestThrottle(t)
	cookieTestUser(t, "locked@example.com")
	for range 2 {
		callHandler(loginUser, "/api/user/login", loginBody("locked@example.com", "wrong-password"))
		callHandler(loginUser, "/api/user/login", loginBody("nobody@example.com", "wrong-password"))
	}

	known := callHandler(loginUser, "/api/user/login", loginBody("locked@example.com", cookieTestPassword))
	unknown := callHandler(loginUser, "/api/user/login", loginBody("nobody@example.com", cookieTestPassword))

	assertSameResponse(t, known, unknown)
	body := known.Body.String()
	if !strings.Contains(body, `"ErrorCode":"too_many_attempts"`) || !strings.Contains(body, `"seconds":"90"`) {
		t.Errorf("throttled login body = %s, want too_many_attempts with 90 seconds", body)
	}
	assertBodyDoesNotMention(t, known, "locked@example.com")
}
