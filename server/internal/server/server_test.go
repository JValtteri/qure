package server

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/alexedwards/argon2id"
)


func TestStartupPasswordHashesUseLoadedSettings(t *testing.T) {
	state.ResetClients()
	t.Cleanup(state.ResetClients)

	previous := c.GetConfig()
	loadConfigAndInitHash(testHashConfigFile(t, 64, 3, 1))
	t.Cleanup(func() {
		loadConfigAndInitHash(testHashConfigFile(
			t, previous.HASH_MEMORY, previous.HASH_ITERATIONS, previous.HASH_PARALLELISM,
		))
	})

	setupFirstAdminUser("admin", deterministicKeyGenerator)

	admin, ok := state.GetClientByEmail("admin")
	if !ok {
		t.Fatalf("Expected: admin client, Got: none\n")
	}
	params, _, _, err := argon2id.DecodeHash(string(admin.Password))
	if err != nil {
		t.Fatalf("Could not decode admin password hash: %v\n", err)
	}
	if params.Memory != 64 || params.Iterations != 3 || params.Parallelism != 1 {
		t.Errorf("Expected: m=64,t=3,p=1, Got: m=%d,t=%d,p=%d\n",
			params.Memory, params.Iterations, params.Parallelism)
	}
}

func testHashConfigFile(t *testing.T, memory uint32, iterations uint32, parallelism uint8) string {
	t.Helper()
	configFile := filepath.Join(t.TempDir(), "config.json")
	contents := fmt.Sprintf(
		`{"HASH_MEMORY": %d, "HASH_ITERATIONS": %d, "HASH_PARALLELISM": %d}`,
		memory, iterations, parallelism,
	)
	if err := os.WriteFile(configFile, []byte(contents), 0o600); err != nil {
		t.Fatalf("Could not write test config: %v\n", err)
	}
	return configFile
}
