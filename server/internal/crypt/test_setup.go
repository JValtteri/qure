package crypt

import "time"

// SetHashConcurrencyForTest is a test-only hook: it replaces the Argon2id
// concurrency cap until the returned restore function runs. An observer set
// by ObserveHashOperationsForTest is kept.
func SetHashConcurrencyForTest(limit int, wait time.Duration) func() {
	replacement := newHashSlots(limit, wait)
	replacement.observe = argonSlots.Load().observe
	previous := argonSlots.Swap(replacement)
	return func() { argonSlots.Store(previous) }
}

// ObserveHashOperationsForTest is a test-only hook: observe is called after
// every Argon2id operation (hash or comparison), while that operation still
// holds its concurrency slot, until the returned restore function runs. The
// current concurrency cap is kept: the observed slots share its tokens.
func ObserveHashOperationsForTest(observe func()) func() {
	current := argonSlots.Load()
	observed := *current
	observed.observe = observe
	previous := argonSlots.Swap(&observed)
	return func() { argonSlots.Store(previous) }
}
