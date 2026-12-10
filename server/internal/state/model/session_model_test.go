package model

import (
	"bytes"
	"encoding/gob"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

// Sessions were saved while Fingerprint was a crypt.Hash. Gob stores both
// named string types as plain strings, so those sessions still load into the
// current Session with their fingerprint hash intact.
func TestSessionSavedWithPasswordHashTypeFingerprintLoads(t *testing.T) {
	type oldSession struct {
		Key         crypt.Key
		ExpiresDt   utils.Epoch
		Fingerprint crypt.Hash
	}
	saved := map[crypt.Key]oldSession{
		"key": {Key: "key", ExpiresDt: 42, Fingerprint: crypt.Hash("$argon2id$v=19$m=1,t=1,p=1$c2FsdA$aGFzaA")},
	}
	var buffer bytes.Buffer
	if err := gob.NewEncoder(&buffer).Encode(saved); err != nil {
		t.Fatalf("encoding: %v", err)
	}

	var loaded map[crypt.Key]Session
	if err := gob.NewDecoder(&buffer).Decode(&loaded); err != nil {
		t.Fatalf("decoding into the current Session: %v", err)
	}
	got := loaded["key"]
	if got.Key != "key" || got.ExpiresDt != 42 || string(got.Fingerprint) != string(saved["key"].Fingerprint) {
		t.Errorf("loaded session %+v, want %+v", got, saved["key"])
	}
}
