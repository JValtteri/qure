package config

// SetExtraStrictSessionsForTest is a test-only setup hook. It writes the
// startup config value directly instead of reloading a config file at runtime;
// config is frozen once the server starts. Callers must invoke it before any
// request goroutine starts and call the returned restore function afterwards.
func SetExtraStrictSessionsForTest(enabled bool) func() {
	original := loadedConfig.EXTRA_STRICT_SESSIONS
	loadedConfig.EXTRA_STRICT_SESSIONS = enabled
	return func() { loadedConfig.EXTRA_STRICT_SESSIONS = original }
}

// SetMaxSessionsPerClientForTest is a test-only setup hook with the same
// contract as SetExtraStrictSessionsForTest.
func SetMaxSessionsPerClientForTest(limit int) func() {
	original := loadedConfig.MAX_SESSIONS_PER_CLIENT
	loadedConfig.MAX_SESSIONS_PER_CLIENT = limit
	return func() { loadedConfig.MAX_SESSIONS_PER_CLIENT = original }
}

// SetInsecureSessionCookieForTest is a test-only setup hook with the same
// contract as SetExtraStrictSessionsForTest.
func SetInsecureSessionCookieForTest(enabled bool) func() {
	original := loadedConfig.INSECURE_SESSION_COOKIE
	loadedConfig.INSECURE_SESSION_COOKIE = enabled
	return func() { loadedConfig.INSECURE_SESSION_COOKIE = original }
}

// SetDBFileNameForTest is a test-only setup hook with the same contract as
// SetExtraStrictSessionsForTest.
func SetDBFileNameForTest(name string) func() {
	original := loadedConfig.DB_FILE_NAME
	loadedConfig.DB_FILE_NAME = name
	return func() { loadedConfig.DB_FILE_NAME = original }
}
