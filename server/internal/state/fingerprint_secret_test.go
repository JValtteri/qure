package state

import (
	"bytes"
	"encoding/base64"
	"encoding/gob"
	"encoding/hex"
	"log"
	"os"
	"path/filepath"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
)

// useFingerprintSecret installs a known secret and restores the previous one.
func useFingerprintSecret(t *testing.T, secret []byte) {
	t.Helper()
	previous := crypt.FingerprintSecret()
	crypt.SetFingerprintSecret(secret)
	t.Cleanup(func() { crypt.SetFingerprintSecret(previous) })
}

func TestFingerprintSecretPersistsAcrossRestart(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "db.gob")
	useFingerprintSecret(t, bytes.Repeat([]byte{9}, 32))
	t.Cleanup(c.SetExtraStrictSessionsForTest(true))
	email := "restart@example.com"
	id := newSessionTestClient(t, email)
	key, err := AddSession(id, "guest", email, false, crypt.HashFingerprint("browser-a"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	before := crypt.HashFingerprint("browser-a")

	Save(filename)
	// A restart: empty state and no secret in memory.
	ResetClients()
	crypt.SetFingerprintSecret(nil)
	Load(filename)

	if after := crypt.HashFingerprint("browser-a"); after != before {
		t.Errorf("fingerprint hash changed across restart: %q, want %q", after, before)
	}
	if _, err := ResumeSession(key, "browser-a"); err != nil {
		t.Errorf("strict session rejected after restart: %v", err)
	}
}

// legacyStore has the fields of db.gob as written before the fingerprint
// secret was persisted. gob matches fields by name, so this encodes exactly
// what an older server saved.
type legacyStore struct {
	Clients      map[crypt.ID]*model.Client
	Events       map[crypt.ID]model.Event
	Reservations map[crypt.ID]model.Reservation
}

func TestOldDbFileWithoutSecretLoads(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "db.gob")
	t.Cleanup(c.SetExtraStrictSessionsForTest(false))
	useFingerprintSecret(t, bytes.Repeat([]byte{4}, 32))
	email := "old-db@example.com"
	id := newSessionTestClient(t, email)
	key, err := AddSession(id, "guest", email, false, legacyFingerprintHash(t, "old-browser"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	var buffer bytes.Buffer
	func() {
		unlock := lockAllStateRead()
		defer unlock()
		store := legacyStore{Clients: clients.ByID, Events: events, Reservations: reservations.ByID}
		if err := gob.NewEncoder(&buffer).Encode(store); err != nil {
			t.Fatalf("encoding old-format db: %v", err)
		}
	}()
	if err := os.WriteFile(filename, buffer.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	ResetClients()
	crypt.SetFingerprintSecret(nil)
	Load(filename)

	if _, found := GetClientByEmail(email); !found {
		t.Fatal("client from the old db file was not loaded")
	}
	if _, err := ResumeSession(key, "new-browser"); err != nil {
		t.Errorf("session from the old db file rejected: %v", err)
	}
	if len(crypt.FingerprintSecret()) == 0 {
		t.Error("no fingerprint secret after loading an old db file")
	}
}

func TestFingerprintSecretIsNeverLogged(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "db.gob")
	var output bytes.Buffer
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	useFingerprintSecret(t, nil)

	email := "logged@example.com"
	id := newSessionTestClient(t, email)
	key, _ := AddSession(id, "guest", email, false, crypt.HashFingerprint("fp"))
	ResumeSession(key, "fp")
	Save(filename)
	ResetClients()
	Load(filename)
	Load(filepath.Join(t.TempDir(), "missing.gob"))

	secret := crypt.FingerprintSecret()
	for _, encoded := range []string{
		string(secret),
		hex.EncodeToString(secret),
		base64.StdEncoding.EncodeToString(secret),
		base64.RawStdEncoding.EncodeToString(secret),
		base64.URLEncoding.EncodeToString(secret),
	} {
		if bytes.Contains(output.Bytes(), []byte(encoded)) {
			t.Fatalf("log output contains the fingerprint secret")
		}
	}
}
