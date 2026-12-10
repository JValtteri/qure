package middleware

import (
	"sync/atomic"
	"time"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/throttle"
)

// loginThrottle slows down repeated failed logins to one account. It is keyed
// by the email as sent, whether or not an account exists, so throttling
// behaves the same for unknown emails and does not reveal which exist.
var loginThrottle atomic.Pointer[throttle.Throttle]

func init() {
	InitLoginThrottle()
}

// InitLoginThrottle builds the login throttle from the loaded startup config.
// It must run before the server starts handling requests; it forgets all
// recorded failures.
func InitLoginThrottle() {
	loginThrottle.Store(throttle.New(loginThrottleSettings(c.GetConfig()), time.Now))
}

func loginThrottleSettings(cfg c.Config) throttle.Settings {
	return throttle.Settings{
		MaxFailures: cfg.LOGIN_THROTTLE_MAX_FAILURES,
		BaseBackoff: time.Duration(cfg.LOGIN_THROTTLE_BASE_SECONDS) * time.Second,
		MaxBackoff:  time.Duration(cfg.LOGIN_THROTTLE_MAX_SECONDS) * time.Second,
		MaxEntries:  cfg.LOGIN_THROTTLE_MAX_ENTRIES,
	}
}

// SetLoginThrottleForTest is a test-only hook that replaces the login
// throttle, for example with one driven by a manual clock. Call the returned
// restore function afterwards.
func SetLoginThrottleForTest(t *throttle.Throttle) func() {
	previous := loginThrottle.Swap(t)
	return func() { loginThrottle.Store(previous) }
}
