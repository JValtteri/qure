package state

import "github.com/JValtteri/qure/server/internal/crypt"

// SetSessionKeyGeneratorForTest is a test-only hook: it replaces the session
// key generator, so tests in other packages can make session creation fail.
// Call the returned function to restore the previous generator.
func SetSessionKeyGeneratorForTest(generator func() (crypt.Key, error)) func() {
	defer lockClientsWrite()()
	previous := createSessionKey
	createSessionKey = generator
	return func() {
		defer lockClientsWrite()()
		createSessionKey = previous
	}
}
