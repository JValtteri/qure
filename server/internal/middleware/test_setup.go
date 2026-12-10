package middleware

import "github.com/JValtteri/qure/server/internal/throttle"

// SetLoginThrottleForTest is a test-only hook that replaces the login
// throttle, for example with one driven by a manual clock. Call the returned
// restore function afterwards.
func SetLoginThrottleForTest(t *throttle.Throttle) func() {
	previous := loginThrottle.Swap(t)
	return func() { loginThrottle.Store(previous) }
}
