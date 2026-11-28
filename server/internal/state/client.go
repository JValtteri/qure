package state

import (
	"fmt"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/state/model"
)


func getClientByEmailLocked(email string) (*model.Client, bool) {
	client, found := clients.ByEmail[email]
	return client, found
}

func getClientByIDLocked(clientID crypt.ID) (*model.Client, bool) {
	client, found := clients.ByID[clientID]
	return client, found
}

func getClientBySessionLocked(sessionKey crypt.Key) (*model.Client, bool) {
	client, found := clients.BySession[sessionKey]
	return client, found
}

func GetClientByEmail(email string) (*model.Client, bool) {
	defer lockClientsRead()()
	client, found := getClientByEmailLocked(email)
	return client.Clone(), found
}

func GetClientByID(clientID crypt.ID) (*model.Client, bool) {
	defer lockClientsRead()()
	client, found := getClientByIDLocked(clientID)
	return client.Clone(), found
}

// Returns: Client, Found
func GetClientBySession(sessionKey crypt.Key) (*model.Client, bool) {
	defer lockClientsRead()()
	client, found := getClientBySessionLocked(sessionKey)
	return client.Clone(), found
}

// lockClientsRead and lockClientsWrite hold both the state-owned lock and the
// legacy model lock. The model lock is still used by reservation and
// persistence code; holding both keeps those paths consistent until they are
// migrated in later tickets.
func lockClientsRead() func() {
	clientsMu.RLock()
	clients.RLock()
	return func() {
		clients.RUnlock()
		clientsMu.RUnlock()
	}
}

func lockClientsWrite() func() {
	clientsMu.Lock()
	clients.Lock()
	return func() {
		clients.Unlock()
		clientsMu.Unlock()
	}
}

// GetClientByEmailCopy returns a cloned client. It is safe for callers to read without holding state locks.
func GetClientByEmailCopy(email string) (*model.Client, bool) {
	defer lockClientsRead()()
	client, found := getClientByEmailLocked(email)
	return client.Clone(), found
}

// GetClientByIDCopy returns a cloned client. It is safe for callers to read without holding state locks.
func GetClientByIDCopy(clientID crypt.ID) (*model.Client, bool) {
	defer lockClientsRead()()
	client, found := getClientByIDLocked(clientID)
	return client.Clone(), found
}

// GetClientBySessionCopy returns a cloned client. It is safe for callers to read without holding state locks.
func GetClientBySessionCopy(sessionKey crypt.Key) (*model.Client, bool) {
	defer lockClientsRead()()
	client, found := getClientBySessionLocked(sessionKey)
	return client.Clone(), found
}

func GetAllClients(isAdmin bool) []model.Client {
	var clientList = []model.Client{}
	if !isAdmin {
		return clientList
	}
	defer lockClientsRead()()
	for _, v := range clients.ByEmail {
		var redactedClient = model.Client{
			Id: v.Id,
			CreatedDt: v.CreatedDt,
			ExpiresDt: v.ExpiresDt,
			IsTemporary: v.IsTemporary,
			Email: v.Email,
			Role: v.Role,
		}
		clientList = append(clientList, redactedClient)
	}
	return clientList
}

func NewClient(role string, email string, password crypt.Key, temp bool) (*model.Client, error) {
	defer lockClientsWrite()()
	client, err := newClientLocked(role, email, password, temp)
	if err != nil {
		return nil, err
	}
	return client.Clone(), nil
}

// NewClientWithSession creates a client and its initial session in one locked
// transaction. Concurrent registrations for the same email therefore produce
// at most one client and one session.
func NewClientWithSession(
	role string,
	email string,
	password crypt.Key,
	fingerprint crypt.Hash,
) (crypt.ID, crypt.Key, error) {
	defer lockClientsWrite()()
	client, err := newClientLocked(role, email, password, false)
	if err != nil {
		return "", "", fmt.Errorf("error creating client: %v", err)
	}
	sessionKey, err := addSessionLocked(client, role, email, false, fingerprint)
	if err != nil {
		return "", "", fmt.Errorf("error creating key: %v", err)
	}
	return client.Id, sessionKey, nil
}

func ChangeClientPassword(clientID crypt.ID, password crypt.Key) error {
	defer lockClientsWrite()()
	client, found := getClientByIDLocked(clientID)
	if !found {
		return fmt.Errorf("client not found: %v", clientID)
	}
	client.Password = crypt.GenerateHash(password)
	return nil
}

func ChangeClientRole(clientID crypt.ID, role string) error {
	defer lockClientsWrite()()
	client, found := getClientByIDLocked(clientID)
	if !found {
		return fmt.Errorf("client not found: %v", clientID)
	}
	client.Role = role
	return nil
}

func RemoveClient(clientID crypt.ID) error {
	defer lockClientsWrite()()
	client, found := getClientByIDLocked(clientID)
	if !found {
		return fmt.Errorf("client not found: %v", clientID)
	}
	// TODO: Remove reservations
	clearSessionsLocked(client)
	delete(clients.ByEmail, client.Email)
	delete(clients.ByID, client.Id)
	return nil
}

func AdminClientExists() bool {
	defer lockClientsRead()()
	for _, v := range clients.ByEmail {
		if v.Role == "admin" {
			return true
		}
	}
	return false
}

func newClientLocked(role string, email string, password crypt.Key, isTemp bool) (*model.Client, error) {
	if _, exists := clients.ByEmail[email]; exists {
		return nil, fmt.Errorf("error: client email not unique")
	}
	id, err := createUniqueClientIDLocked()
	if err != nil {
		return nil, fmt.Errorf("error: Creating a new client\n%v", err)
	}
	storedPassword := password
	if isTemp {
		storedPassword = crypt.Key(id)
	}
	client := model.CreateClient(id, calculateExpiration(isTemp), email, storedPassword, role)
	client.IsTemporary = isTemp
	registerClientLocked(client)
	return client, nil
}

func createUniqueClientIDLocked() (crypt.ID, error) {
	var id crypt.ID
	for i := 0; i < 5; i++ {
		candidate, err := crypt.CreateKey(&id, 16)
		if err != nil {
			return candidate, err
		}
		if _, exists := clients.ByID[candidate]; !exists {
			return candidate, nil
		}
	}
	return id, fmt.Errorf("failed to generate unique client ID after 5 tries")
}

func createUniqueSessionKeyLocked() (crypt.Key, error) {
	var key crypt.Key
	for i := 0; i < 5; i++ {
		candidate, err := crypt.CreateKey(&key, c.GetConfig().SESSION_KEY_LENGTH)
		if err != nil {
			return candidate, err
		}
		if _, exists := clients.BySession[candidate]; !exists {
			return candidate, nil
		}
	}
	return key, fmt.Errorf("failed to generate unique session key after 5 tries")
}

func registerClientLocked(client *model.Client) {
	clients.ByID[client.Id] = client
	clients.ByEmail[client.Email] = client
}

func addSessionLocked(
	client *model.Client,
	role string,
	email string,
	temp bool,
	fingerprint crypt.Hash,
) (crypt.Key, error) {
	sessionKey, err := createUniqueSessionKeyLocked()
	if err != nil {
		return sessionKey, fmt.Errorf("error adding session %v", err)
	}
	appendSessionLocked(client, sessionKey, fingerprint)
	return sessionKey, nil
}

func appendSessionLocked(client *model.Client, sessionKey crypt.Key, fingerprint crypt.Hash) {
	session := model.Session{
		Key:         sessionKey,
		ExpiresDt:   utils.EpochNow() + c.GetConfig().MAX_SESSION_AGE,
		Fingerprint: fingerprint,
	}
	if !c.GetConfig().EXTRA_STRICT_SESSIONS {
		session.Key = crypt.Key(fmt.Sprintf("%s%s", sessionKey, fingerprint))
	}
	client.Sessions[sessionKey] = session
	clients.BySession[sessionKey] = client
}

func calculateExpiration(temp bool) utils.Epoch {
	var expire utils.Epoch = 0
    if temp {
        expire = utils.EpochNow() + c.GetConfig().TEMP_CLIENT_AGE
    } else {
        expire-- // Set expire to maximum
    }
    return expire
}
