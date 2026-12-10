package state

import (
	"errors"
	"fmt"
	"time"
	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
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

// lockClientsRead and lockClientsWrite are the only client lock entry points.
// They are private to state, so callers cannot bypass the boundary.
func lockClientsRead() func() {
	clientsMu.RLock()
	return clientsMu.RUnlock
}

func lockClientsWrite() func() {
	clientsMu.Lock()
	return clientsMu.Unlock
}

func GetAllClients(isAdmin bool) []model.Client {
	var clientList = []model.Client{}
	if !isAdmin {
		return clientList
	}
	defer lockClientsRead()()
	for _, v := range clients.ByEmail {
		var redactedClient = model.Client{
			Id:          v.Id,
			CreatedDt:   v.CreatedDt,
			ExpiresDt:   v.ExpiresDt,
			IsTemporary: v.IsTemporary,
			Email:       v.Email,
			Role:        v.Role,
		}
		clientList = append(clientList, redactedClient)
	}
	return clientList
}

// NewClient creates a client. The password is hashed before the client lock
// is taken; the hash fails with crypt.ErrBusy when Argon2id is saturated.
func NewClient(role string, email string, password crypt.Key, temp bool) (*model.Client, error) {
	passwordHash, err := initialPasswordHash(password, temp)
	if err != nil {
		return nil, err
	}
	defer lockClientsWrite()()
	client, err := newClientLocked(role, email, passwordHash, temp)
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
	passwordHash, err := crypt.GenerateHash(password)
	if err != nil {
		return "", "", err
	}
	defer lockClientsWrite()()
	client, sessionKey, err := newClientWithSessionLocked(role, email, passwordHash, false, fingerprint)
	if err != nil {
		return "", "", err
	}
	return client.Id, sessionKey, nil
}

func ChangeClientPassword(clientID crypt.ID, password crypt.Key) error {
	newHash, err := crypt.GenerateHash(password)
	if err != nil {
		return err
	}
	defer lockClientsWrite()()
	client, found := getClientByIDLocked(clientID)
	if !found {
		return fmt.Errorf("client not found: %v", clientID)
	}
	client.Password = newHash
	return nil
}

// ResetClientPassword replaces a client's password without knowing the old one
// and ends all of the client's sessions, so a reset locks out anyone still
// signed in with the old password. The slow hash is made before the lock.
func ResetClientPassword(clientID crypt.ID, password crypt.Key) error {
	newHash, err := crypt.GenerateHash(password)
	if err != nil {
		return err
	}
	defer lockClientsWrite()()
	client, found := getClientByIDLocked(clientID)
	if !found {
		return ErrClientNotFound
	}
	client.Password = newHash
	clearSessionsLocked(client)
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
	unlock := lockReservationState()
	defer unlock()
	client, found := getClientByIDLocked(clientID)
	if !found {
		return fmt.Errorf("client not found: %v", clientID)
	}
	removeClientLocked(client)
	return nil
}

// removeClientLocked performs the full account cleanup. It requires the
// event -> reservation -> client write locks held by the caller.
func removeClientLocked(client *model.Client) {
	removeReservationsMatchingLocked(func(res model.Reservation) bool {
		return res.Client == client.Id
	})
	removeStaffMemberFromAllEventsLocked(client.Id)
	// The email index is keyed by the deleted account. Emails are unique, so
	// anything still under this email is stale even if it survived cleanup.
	delete(reservations.ByEmail, client.Email)
	clearSessionsLocked(client)
	delete(clients.ByEmail, client.Email)
	delete(clients.ByID, client.Id)
}

// RemoveClientWithCredentials authorizes account deletion against the same
// live client that owns the session and then deletes that client. The slow
// password comparison runs off-lock; every decision that changes state is made
// under the full event -> reservation -> client write lock, so a concurrent
// logout, session expiry, session rotation or password change cannot leave an
// account deleted on stale credentials.
func RemoveClientWithCredentials(credentials Credentials) error {
	snapshot, matches, err := CheckPasswordBySessionKey(credentials.SessionKey, credentials.Password)
	if errors.Is(err, crypt.ErrBusy) {
		return err
	}
	if err != nil {
		// Unknown session but known target: the request may be stale, so it
		// cannot delete anything. An unknown target is reported as not found.
		if errors.Is(err, ErrClientNotFound) && ClientEmailExists(credentials.User) {
			return ErrAuthentication
		}
		return ErrClientNotFound
	}
	if !matches {
		return ErrAuthentication
	}

	unlock := lockReservationState()
	defer unlock()

	client, err := recheckPasswordLocked(snapshot)
	if err != nil {
		return err
	}
	if _, emailFound := getClientByEmailLocked(credentials.User); !emailFound {
		return ErrClientNotFound
	}
	if client.Email != credentials.User || snapshot.Email != credentials.User {
		return ErrAuthentication
	}
	authorized, err := authenticateSessionLocked(credentials.SessionKey, credentials.Fingerprint)
	if errors.Is(err, crypt.ErrBusy) {
		return err
	}
	if err != nil || authorized == nil || authorized.Id != client.Id {
		return ErrAuthentication
	}

	removeClientLocked(client)
	return nil
}

// ClientEmailExists takes a short client read lock and reports whether the
// email is indexed. It owns the lock, unlike the unexported ...Locked helpers.
func ClientEmailExists(email string) bool {
	defer lockClientsRead()()
	_, found := getClientByEmailLocked(email)
	return found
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

// initialPasswordHash hashes a new client's password. A temporary client gets
// no usable password here: it is given one (its reservation ID) in the same
// transaction that books its reservation, so hashing one now would be wasted
// Argon2id work.
func initialPasswordHash(password crypt.Key, isTemp bool) (crypt.Hash, error) {
	if isTemp {
		return "", nil
	}
	return crypt.GenerateHash(password)
}

func newClientLocked(role string, email string, passwordHash crypt.Hash, isTemp bool) (*model.Client, error) {
	client, err := prepareClientLocked(role, email, passwordHash, isTemp)
	if err != nil {
		return nil, err
	}
	registerClientLocked(client)
	return client, nil
}

// newClientWithSessionLocked builds the client and its first session before
// publishing either index, so a failed session key leaves no registered client.
func newClientWithSessionLocked(
	role string,
	email string,
	passwordHash crypt.Hash,
	isTemp bool,
	fingerprint crypt.Hash,
) (*model.Client, crypt.Key, error) {
	client, err := prepareClientLocked(role, email, passwordHash, isTemp)
	if err != nil {
		return nil, "", fmt.Errorf("error creating client: %w", err)
	}
	sessionKey, err := addSessionLocked(client, fingerprint)
	if err != nil {
		return nil, "", fmt.Errorf("error creating key: %v", err)
	}
	registerClientLocked(client)
	return client, sessionKey, nil
}

func prepareClientLocked(role string, email string, passwordHash crypt.Hash, isTemp bool) (*model.Client, error) {
	if _, exists := clients.ByEmail[email]; exists {
		return nil, ErrEmailNotUnique
	}
	id, err := createUniqueClientIDLocked()
	if err != nil {
		return nil, fmt.Errorf("error: Creating a new client\n%v", err)
	}
	client := model.CreateClient(id, calculateExpiration(isTemp), email, passwordHash, role)
	client.IsTemporary = isTemp
	return client, nil
}

func createUniqueClientIDLocked() (crypt.ID, error) {
	return uniqueGeneratedValue("client ID",
		func() (crypt.ID, error) {
			var id crypt.ID
			return crypt.CreateKey(&id, 16)
		},
		func(id crypt.ID) bool {
			_, exists := clients.ByID[id]
			return exists
		},
	)
}

type sessionKeyGenerator func() (crypt.Key, error)

// createSessionKey is the replaceable seam for tests, like encodeGob. It is
// only called by state operations while the client lock is held.
var createSessionKey sessionKeyGenerator = createUniqueSessionKeyLocked

// SetSessionKeyGeneratorForTest replaces the session key generator, so tests
// in other packages can make session creation fail. Call the returned function
// to restore the previous generator.
func SetSessionKeyGeneratorForTest(generator func() (crypt.Key, error)) func() {
	defer lockClientsWrite()()
	previous := createSessionKey
	createSessionKey = generator
	return func() {
		defer lockClientsWrite()()
		createSessionKey = previous
	}
}

func createUniqueSessionKeyLocked() (crypt.Key, error) {
	return uniqueGeneratedValue("session key",
		func() (crypt.Key, error) {
			var key crypt.Key
			return crypt.CreateKey(&key, c.GetConfig().SESSION_KEY_LENGTH)
		},
		func(key crypt.Key) bool {
			_, exists := clients.BySession[key]
			return exists
		},
	)
}

func registerClientLocked(client *model.Client) {
	clients.ByID[client.Id] = client
	clients.ByEmail[client.Email] = client
}

func addSessionLocked(client *model.Client, fingerprint crypt.Hash) (crypt.Key, error) {
	sessionKey, err := createSessionKey()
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
		IssuedNano:  time.Now().UnixNano(),
	}
	if !c.GetConfig().EXTRA_STRICT_SESSIONS {
		session.Key = crypt.Key(fmt.Sprintf("%s%s", sessionKey, fingerprint))
	}
	client.Sessions[sessionKey] = session
	clients.BySession[sessionKey] = client
	dropOldestSessionsLocked(client, sessionKey)
}

// dropOldestSessionsLocked removes the client's oldest sessions until it has
// no more than MAX_SESSIONS_PER_CLIENT. The session just added is never
// dropped. Sessions saved before IssuedNano existed count as oldest; ties
// fall back to the earlier expiry. It requires the client write lock.
func dropOldestSessionsLocked(client *model.Client, keep crypt.Key) {
	limit := max(c.GetConfig().MAX_SESSIONS_PER_CLIENT, 1)
	for len(client.Sessions) > limit {
		var oldestKey crypt.Key
		var oldest model.Session
		found := false
		for key, session := range client.Sessions {
			if key == keep {
				continue
			}
			if !found || sessionIsOlder(session, oldest) {
				oldestKey, oldest, found = key, session, true
			}
		}
		if !found {
			return
		}
		removeSessionLocked(client, oldestKey)
	}
}

func sessionIsOlder(a, b model.Session) bool {
	if a.IssuedNano != b.IssuedNano {
		return a.IssuedNano < b.IssuedNano
	}
	return a.ExpiresDt < b.ExpiresDt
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
