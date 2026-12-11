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

// trustedDevices holds what logins with a trusted-device token need.
var trustedDevices atomic.Pointer[trustedDeviceSettings]

// trustedDeviceSettings configures trusted-device logins. A login with a
// valid token is throttled per token by throttle instead of per account.
type trustedDeviceSettings struct {
	throttle *throttle.Throttle
	now      func() time.Time
	maxAge   time.Duration
}

func init() {
	InitLoginThrottle()
}

// InitLoginThrottle builds the login throttles from the loaded startup
// config. It must run before the server starts handling requests; it forgets
// all recorded failures.
func InitLoginThrottle() {
	cfg := c.GetConfig()
	loginThrottle.Store(throttle.New(loginThrottleSettings(cfg), time.Now))
	deviceSettings := loginThrottleSettings(cfg)
	deviceSettings.MaxFailures = cfg.TRUSTED_DEVICE_MAX_FAILURES
	trustedDevices.Store(&trustedDeviceSettings{
		throttle: throttle.New(deviceSettings, time.Now),
		now:      time.Now,
		maxAge:   time.Duration(max(cfg.TRUSTED_DEVICE_DAYS, 1)) * 24 * time.Hour,
	})
}

// TrustedDeviceMaxAge is how long a trusted-device token stays valid: the
// lifetime tokens are verified with, so the cookie carrying one can be given
// the same Max-Age.
func TrustedDeviceMaxAge() time.Duration {
	return trustedDevices.Load().maxAge
}

func loginThrottleSettings(cfg c.Config) throttle.Settings {
	return throttle.Settings{
		MaxFailures: cfg.LOGIN_THROTTLE_MAX_FAILURES,
		BaseBackoff: time.Duration(cfg.LOGIN_THROTTLE_BASE_SECONDS) * time.Second,
		MaxBackoff:  time.Duration(cfg.LOGIN_THROTTLE_MAX_SECONDS) * time.Second,
		MaxEntries:  cfg.LOGIN_THROTTLE_MAX_ENTRIES,
	}
}
