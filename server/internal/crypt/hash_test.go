package crypt

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/alexedwards/argon2id"
)


func TestHash(t *testing.T) {
    input := Key("password")
    length := 32
    got, _ := GenerateHash(input)
    fragments := strings.Split(string(got), ",p=1$")
    if len(fragments[1]) < length {
        t.Errorf("Expected: %v < %v\n", length, len(fragments[1]))
    }
}

func TestCompareHash(t *testing.T) {
    password := Key("password")
    expect := true
    hash, _ := GenerateHash(password)
    got, _ := CompareToHash(password, hash)
    if got == false {
        t.Errorf("Expected: %v, Got: %v\n", expect, got)
    }
}

func TestCompareBadHash(t *testing.T) {
    password := Key("password")
    wrongpass := Key("passw0rd")
    expect := false
    hash, _ := GenerateHash(password)
    badhash, _ := GenerateHash(wrongpass)
    t.Logf("\nHash: %v\n", hash)
    t.Logf("\nHash: %v\n", badhash)
    got, _ := CompareToHash(password, badhash)
    if got != false {
        t.Errorf("Expected: %v, Got: %v\n", expect, got)
    }
}

func TestGenerateHashUsesLoadedHashSettings(t *testing.T) {
    useHashConfig(t, 64, 3, 1)

    hash, _ := GenerateHash(Key("password"))
    params, _, _, err := argon2id.DecodeHash(string(hash))
    if err != nil {
        t.Fatalf("Could not decode generated hash: %v\n", err)
    }
    if params.Memory != 64 || params.Iterations != 3 || params.Parallelism != 1 {
        t.Errorf("Expected: m=64,t=3,p=1, Got: m=%d,t=%d,p=%d\n",
            params.Memory, params.Iterations, params.Parallelism)
    }
}

func TestOldHashStillVerifiesWithLoadedHashSettings(t *testing.T) {
    password := Key("password")
    oldHash, err := argon2id.CreateHash(string(password), &argon2id.Params{
        Memory: 32,
        Iterations: 1,
        Parallelism: 1,
        SaltLength: 16,
        KeyLength: 32,
    })
    if err != nil {
        t.Fatalf("Could not create old hash: %v\n", err)
    }
    useHashConfig(t, 64, 3, 1)

    if match, _ := CompareToHash(password, Hash(oldHash)); !match {
        t.Errorf("Expected: true, Got: false\n")
    }
}

// useHashConfig loads startup config with the given hash settings and restores
// the previous settings when the test finishes.
func useHashConfig(t *testing.T, memory uint32, iterations uint32, parallelism uint8) {
    t.Helper()
    previous := c.GetConfig()
    loadHashConfig(t, memory, iterations, parallelism)
    t.Cleanup(func() {
        loadHashConfig(t, previous.HASH_MEMORY, previous.HASH_ITERATIONS, previous.HASH_PARALLELISM)
    })
}

func loadHashConfig(t *testing.T, memory uint32, iterations uint32, parallelism uint8) {
    t.Helper()
    configFile := filepath.Join(t.TempDir(), "config.json")
    contents := fmt.Sprintf(
        `{"HASH_MEMORY": %d, "HASH_ITERATIONS": %d, "HASH_PARALLELISM": %d}`,
        memory, iterations, parallelism,
    )
    if err := os.WriteFile(configFile, []byte(contents), 0o600); err != nil {
        t.Fatalf("Could not write test config: %v\n", err)
    }
    c.LoadConfig(configFile)
    InitHashParameters()
}
