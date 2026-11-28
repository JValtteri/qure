package state

import "fmt"

// uniqueGeneratedValue retries generation until it finds a value the caller's
// locked index does not already contain. The caller must hold the lock that
// protects the index passed to exists.
func uniqueGeneratedValue[K comparable](label string, generate func() (K, error), exists func(K) bool) (K, error) {
	var zero K
	for i := 0; i < 5; i++ {
		candidate, err := generate()
		if err != nil {
			return candidate, err
		}
		if !exists(candidate) {
			return candidate, nil
		}
	}
	return zero, fmt.Errorf("failed to generate unique %s after 5 tries", label)
}
