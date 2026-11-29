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
