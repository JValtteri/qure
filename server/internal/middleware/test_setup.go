package middleware

import (
	"time"

	"github.com/JValtteri/qure/server/internal/throttle"
)

// SetLoginThrottleForTest is a test-only hook that replaces the login
// throttle, for example with one driven by a manual clock. Call the returned
// restore function afterwards.
func SetLoginThrottleForTest(t *throttle.Throttle) func() {
	previous := loginThrottle.Swap(t)
	return func() { loginThrottle.Store(previous) }
}

// SetTrustedDevicesForTest is a test-only hook that replaces the per-device
// login throttle, the clock trusted-device tokens are issued and checked
// with, and their lifetime. Call the returned restore function afterwards.
func SetTrustedDevicesForTest(t *throttle.Throttle, now func() time.Time, maxAge time.Duration) func() {
	previous := trustedDevices.Swap(&trustedDeviceSettings{throttle: t, now: now, maxAge: maxAge})
	return func() { trustedDevices.Store(previous) }
}
