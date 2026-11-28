package model

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Model types hold data only. Lock ownership and lock-taking wrappers belong
// exclusively to the state package.
func TestModelHasNoLockOwnership(t *testing.T) {
	forbidden := map[string]bool{
		"Lock":               true,
		"Unlock":             true,
		"RLock":              true,
		"RUnlock":            true,
		"Register":           true,
		"Amend":              true,
		"Cancel":             true,
		"Update":             true,
		"AddSession":         true,
		"ClearSessions":      true,
		"AddReservation":     true,
		"RemoveReservation":  true,
		"GetClientBySession": true,
	}
	for _, value := range []any{
		Clients{}, &Clients{},
		Reservations{}, &Reservations{},
		Client{}, &Client{},
		Event{}, &Event{},
		Reservation{}, &Reservation{},
	} {
		typ := reflect.TypeOf(value)
		for i := 0; i < typ.NumMethod(); i++ {
			if forbidden[typ.Method(i).Name] {
				t.Errorf("%v exposes bypass method %v", typ, typ.Method(i).Name)
			}
		}
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read model directory: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		source, err := os.ReadFile(filepath.Join(".", entry.Name()))
		if err != nil {
			t.Fatalf("read %v: %v", entry.Name(), err)
		}
		if strings.Contains(string(source), "sync.RWMutex") {
			t.Errorf("%v declares a package-level or embedded mutex", entry.Name())
		}
	}
}
