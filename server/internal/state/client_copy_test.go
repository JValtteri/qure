package state

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
)

func TestClientCopyIsolatesMutableState(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	email := "client-copy@example.com"
	fingerprint := crypt.GenerateHash("0.0.0.0")
	id, key, err := NewClientWithSession("guest", email, crypt.Key("password"), fingerprint)
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	copied, found := GetClientByIDCopy(id)
	if !found {
		t.Fatalf("Expected client copy")
	}
	copied.Email = "mutated@example.com"
	copied.Role = "admin"
	copied.Sessions[key] = model.Session{Key: key}
	delete(copied.Sessions, key)

	original, found := GetClientByID(id)
	if !found {
		t.Fatalf("Expected original client")
	}
	if original.Email != email {
		t.Fatalf("Copy mutation changed email to %q", original.Email)
	}
	if original.Role != "guest" {
		t.Fatalf("Copy mutation changed role to %q", original.Role)
	}
	if session, found := original.Sessions[key]; !found || session.Fingerprint != fingerprint {
		t.Fatalf("Copy mutation changed stored sessions: %+v", original.Sessions)
	}
	if _, found := GetClientBySessionCopy(key); !found {
		t.Fatalf("Copy mutation removed the session index")
	}
}

func TestClientMutatorsUseIDs(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	email := "client-mutators@example.com"
	id, key, err := NewClientWithSession("guest", email, crypt.Key("password"), crypt.GenerateHash("0.0.0.0"))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	if err := ChangeClientPassword(id, crypt.Key("new-password")); err != nil {
		t.Fatalf("ChangeClientPassword: %v", err)
	}
	client, found := GetClientByIDCopy(id)
	if !found {
		t.Fatalf("Expected client after password change")
	}
	if !crypt.CompareToHash("new-password", client.Password) {
		t.Fatalf("Password was not changed by ID")
	}

	if err := ChangeClientRole(id, "staff"); err != nil {
		t.Fatalf("ChangeClientRole: %v", err)
	}
	client, found = GetClientByIDCopy(id)
	if !found || client.Role != "staff" {
		t.Fatalf("Role was not changed by ID: %+v", client)
	}

	if _, err := AddSession(id, "staff", email, false, crypt.GenerateHash("0.0.0.0")); err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	if err := RemoveClient(id); err != nil {
		t.Fatalf("RemoveClient: %v", err)
	}
	if _, found := GetClientByIDCopy(id); found {
		t.Fatalf("Client still found by ID after removal")
	}
	if _, found := GetClientByEmailCopy(email); found {
		t.Fatalf("Client still found by email after removal")
	}
	if _, found := GetClientBySessionCopy(key); found {
		t.Fatalf("Client still found by initial session after removal")
	}
}
