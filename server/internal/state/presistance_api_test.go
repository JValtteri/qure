package state

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/saveload"
	"github.com/JValtteri/qure/server/internal/utils"
	"github.com/JValtteri/qure/server/internal/testjson"
)

const testFileName = "test.gob"
const email = "temp@example.com"

func TestSaveLoadAndReIndexClients(t *testing.T) {
	filename := filepath.Join(t.TempDir(), testFileName)
	client1, err := NewClient("test", email, crypt.Key("asdf"), true)
	if err != nil {
		t.Errorf("Expected: %v, Got: %v\n", nil, err)
	}
	clientId := client1.Id

	Save(filename)
	ResetClients()
	Load(filename)

	client, ok := clients.ByEmail[email]
	if !ok {
		t.Errorf("Expected: %v, Got: %v\n", true, ok)
	}
	if client.Id != clientId {
		t.Errorf("Expected: %v, Got: %v\n", clientId, client.Id)
	}
}

func TestSaveLoadAndReIndexReservations(t *testing.T) {
	filename := filepath.Join(t.TempDir(), testFileName)
	ResetEvents()
	ResetClients()
	role := "test"
	fingerprint := "0.0.0.0"
	time := utils.Epoch(1100)
	size := 1
	temp := false
	timeslot := setTimeslot(5)
	client, err := NewClient(role, email, crypt.Key("asdf"), temp)
	if err != nil {
		t.Fatalf("Error in creating client: %v", err)
	}
	sessionKey, _ := AddSession(client.Id, role, email, temp, crypt.HashFingerprint(fingerprint))
	event := EventFromJson(testjson.EventJson)
	eventID, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	event.Append(timeslot, time)
	MakeReservation(sessionKey, email, fingerprint, crypt.HashFingerprint(fingerprint), size, eventID, time, crypt.ID(""))

	Save(filename)
	ResetClients()
	Load(filename)
	if _, ok := reservations.ByEmail[email] ; !ok {
		t.Errorf("Expected: %v, Got: %v\n", true, ok)
	}
	if _, ok := clients.BySession[sessionKey] ; !ok {
		t.Errorf("Expected: %v, Got: %v\n", true, ok)
	}
}

// Tests that concurrent saves do not race or corrupt the GOB file.
func TestMultipleSaves(t *testing.T) {
	filename := filepath.Join(t.TempDir(), testFileName)
	var saves sync.WaitGroup
	for i := 0; i < 3; i++ {
		saves.Add(1)
		go func() {
			defer saves.Done()
			Save(filename)
		}()
	}
	saves.Wait()
	if _, err := saveload.LoadGob(filename); err != nil {
		t.Fatalf("saved GOB file is not readable: %v", err)
	}
}
