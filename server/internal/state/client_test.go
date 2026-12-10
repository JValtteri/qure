package state

import (
	"errors"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
)


func TestCreateClient(t *testing.T) {
    email := "example@example.com"
    role := "test"
    _, err := NewClient(role, email, crypt.Key("asdf"), false)
    if err != nil {
        t.Errorf("Expected: %v, Got: %v\n", nil, err)
    }
    client, found := GetClientByEmail(email)
    if !found {
        t.Errorf("Expected: %v, Got: %v\n", "found", found)
    }
    email2 := client.GetEmail()
    if email2 != email {
        t.Errorf("Expected: %v, Got: %v\n", email, email2)
    }
    hash := client.GetPasswordHash()
    if len(hash) < 10 {
        t.Errorf("Expected: %v, Got: %v\n", "len(hash) > 10", len(hash))
    }
    role2 := client.GetRole()
    if role2 != role {
        t.Errorf("Expected: %v, Got: %v\n", role, role2)
    }
    admin := client.IsAdmin()
    if admin {
        t.Errorf("Expected: %v, Got: %v\n", "not", admin)
    }

}

func TestCreateTempClient(t *testing.T) {
    email := "temp@example.com"
    _, err := NewClient("test", email, crypt.Key("asdf"), true)
    if err != nil {
        t.Errorf("Expected: %v, Got: %v\n", nil, err)
    }
	if _, ok := clients.ByEmail[email] ; !ok {
		t.Fatalf("Temp client not found\n")
	}
}

func TestCreateDuplicateEmailClient(t *testing.T) {
    expect := "error"
    _, _ = NewClient("test", "example@example.com", crypt.Key("asdf"), false)
    _, err := NewClient("asd", "example@example.com", crypt.Key("asdf"), false)
    if err == nil {
        t.Errorf("Expected: %v, Got: %v\n", expect, err)
    }
}

func TestEditClient(t *testing.T) {
	ResetClients()
	email := "example@example.com"
	role := "test"
	client, _ := NewClient(role, email, crypt.Key("asdf"), false)
	/* Change Client Password */
	ChangeClientPassword(client.Id, "qwerty")
	client, _ = GetClientByID(client.Id)
	ok := passwordMatches(t, "qwerty", client.Password)
	if !ok {
		t.Errorf("Expected: %v, Got: %v\n", true, ok)
	}
	var newRole = "new-test-role"
	/* Change Client Role */
	ChangeClientRole(client.Id, newRole)
	client, ok = GetClientByEmail(email)
	if !ok {
		t.Errorf("Expected: %v, Got: %v\n", true, ok)
	}
	if client.Role != newRole {
		t.Errorf("Expected: %v, Got: %v\n", newRole, client.Role)
	}
}

func TestRemoveClient(t *testing.T) {
    email := "remove@this.com"
    _, _ = NewClient("test", email, crypt.Key("asdf"), false)
    client := clients.ByEmail[email]
    if client.Email != email {
        t.Errorf("Test error: Created client corrupt")
    }
    id := client.Id
    if len(id) < 16 {
        t.Errorf("Test error: Created client corrupt")
    }
	_, err := AddSession(client.Id, "test", email, false, "some fingerprint")
	if err != nil {
		t.Errorf("Test error: Adding Session failed: %v", err)
	}
    RemoveClient(client.Id)
    _, found := clients.ByEmail[email]
    expect := false
    if found {
        t.Errorf("Expected: %v, Got: %v\n", expect, found)
    }
    _, found = clients.ByID[id]
    if found {
        t.Errorf("Expected: %v, Got: %v\n", expect, found)
    }
}

func TestAdminExist(t *testing.T) {
    ResetClients()
    got := AdminClientExists()
    if got != false {
        t.Errorf("Expected: %v, Got: %v\n", false, got)
    }
    _, _ = NewClient("admin", "admin-test@example.com", crypt.Key("asdf"), false)
    got = AdminClientExists()
    if got != true {
        t.Errorf("Expected: %v, Got: %v\n", true, got)
	}
}

func TestGetAllClients(t *testing.T) {
	email := "other@example.com"
	_, err := NewClient("test", email, crypt.Key("asdf"), true)
	if err != nil {
		t.Fatal("Error creating client")
	}
	/* Test Not Admin */
	var resp []model.Client
	t.Logf("%v", resp)
	resp = GetAllClients(false)
	if len(resp) > 0 {
		t.Errorf("Expected: %v, Got: %v\n", 0, len(resp))
	}
	/* Test Correct */
	resp = GetAllClients(true)
	if len(resp) == 0 {
		t.Errorf("Expected: %v, Got: %v\n", "1+", len(resp))
	}
}

func TestResetClientPasswordReplacesHashAndEndsSessions(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)
	email := "reset@example.com"
	id, sessionKey, err := NewClientWithSession("user", email, crypt.Key("old-password"), crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	if err := ResetClientPassword(id, crypt.Key("new-password")); err != nil {
		t.Fatalf("ResetClientPassword: %v", err)
	}

	client, _ := GetClientByID(id)
	if !passwordMatches(t, "new-password", client.Password) {
		t.Error("new password does not match the stored hash")
	}
	if passwordMatches(t, "old-password", client.Password) {
		t.Error("old password still matches the stored hash")
	}
	if _, found := GetClientBySession(sessionKey); found {
		t.Error("session issued before the reset still resolves to the client")
	}
	if len(client.Sessions) != 0 {
		t.Errorf("sessions after reset: got %d, want 0", len(client.Sessions))
	}
}

func TestResetClientPasswordUnknownClient(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)
	if err := ResetClientPassword(crypt.ID("missing"), crypt.Key("new-password")); !errors.Is(err, ErrClientNotFound) {
		t.Fatalf("got %v, want %v", err, ErrClientNotFound)
	}
}
