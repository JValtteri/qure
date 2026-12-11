package clientip

// SetTrustedProxiesForTest is a test-only setup hook. It replaces the
// configured trusted proxies and returns a function that restores the
// previous ones. It panics on a malformed entry.
func SetTrustedProxiesForTest(proxies ...string) func() {
	resolver, err := NewResolver(proxies)
	if err != nil {
		panic(err)
	}
	previous := current.Swap(resolver)
	return func() { current.Store(previous) }
}
