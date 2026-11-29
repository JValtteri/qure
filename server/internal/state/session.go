package state

import (
	"errors"
	"fmt"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

var (
	// ErrClientNotFound identifies a password change for an unknown user.
	ErrClientNotFound = errors.New("client not found")
	// ErrAuthentication identifies failed password or session authentication.
	ErrAuthentication = errors.New("authentication failed")
)

// passwordCompared is a replaceable seam for tests that need to pause after
// an off-lock password comparison and before the caller re-checks the live
// hash. It is a no-op in production.
var passwordCompared = func() {}

// clientPasswordHashCopy copies the stored hash under a short client read
// lock. The copy is safe to compare off-lock, but callers must re-check the
// live hash before acting on the result of that comparison.
func clientPasswordHashCopy(clientID crypt.ID) (crypt.Hash, bool) {
	defer lockClientsRead()()
	client, found := getClientByIDLocked(clientID)
	if !found {
		return "", false
	}
	return client.Password, true
}

// comparePasswordOffLock compares a password against a copied hash without
// holding any state lock. Call passwordCompared afterwards so tests can pause
// between the comparison and the caller's locked re-check.
func comparePasswordOffLock(password crypt.Key, copiedHash crypt.Hash) bool {
	match := crypt.CompareToHash(password, copiedHash)
	passwordCompared()
	return match
}

// sessionCredentials is a short-lived copy of the identity and password hash
// belonging to a session. It is safe to use off-lock only after a live re-check.
type sessionCredentials struct {
	clientID     crypt.ID
	email        string
	passwordHash crypt.Hash
}

// sessionCredentialsCopy resolves a client from the session index under a
// short client read lock and copies what an off-lock credential check needs.
func sessionCredentialsCopy(sessionKey crypt.Key) (sessionCredentials, bool) {
	defer lockClientsRead()()
	client, found := getClientBySessionLocked(sessionKey)
	if !found {
		return sessionCredentials{}, false
	}
	return sessionCredentials{
		clientID:     client.Id,
		email:        client.Email,
		passwordHash: client.Password,
	}, true
}

// getClientWithPasswordHashLocked reads the live client under the caller's
// client lock and reports whether its stored hash still equals expected. The
// string comparison is cheap enough for the re-check after an off-lock compare.
func getClientWithPasswordHashLocked(clientID crypt.ID, expected crypt.Hash) (*model.Client, bool) {
	client, found := getClientByIDLocked(clientID)
	if !found {
		return nil, false
	}
	return client, client.Password == expected
}

func ResumeSession(sessionKey crypt.Key, resumeFingerprint string) (*model.Client, error) {
	defer lockClientsWrite()()
	client, err := authenticateSessionLocked(sessionKey, resumeFingerprint)
	if err != nil {
		if client == nil {
			return nil, err
		}
		return client.Clone(), err
	}
	return client.Clone(), nil
}

// ChangePasswordAndRotate verifies the current password and session, replaces
// the password hash, and replaces all of the client's sessions with one new
// session in a single locked transaction.
func ChangePasswordAndRotate(
	user string,
	sessionKey crypt.Key,
	resumeFingerprint string,
	newSessionFingerprint crypt.Hash,
	currentPassword crypt.Key,
	newPassword crypt.Key,
) (crypt.Key, error) {
	newHash := crypt.GenerateHash(newPassword)
	defer lockClientsWrite()()

	client, found := getClientByEmailLocked(user)
	if !found {
		return "", ErrClientNotFound
	}
	if _, err := authenticateSessionLocked(sessionKey, resumeFingerprint); err != nil {
		return "", ErrAuthentication
	}
	if !crypt.CompareToHash(currentPassword, client.Password) {
		return "", ErrAuthentication
	}

	// Generate the replacement key before changing anything. Once the key
	// exists, the rest of the rotation cannot fail.
	key, err := createSessionKey()
	if err != nil {
		return "", fmt.Errorf("error creating key: %v", err)
	}
	client.Password = newHash
	clearSessionsLocked(client)
	appendSessionLocked(client, key, newSessionFingerprint)
	return key, nil
}

func AddSession(
	clientID crypt.ID,
	role string,
	email string,
	temp bool,
	fingerprint crypt.Hash,
) (crypt.Key, error) {
	defer lockClientsWrite()()
	client, found := getClientByIDLocked(clientID)
	if !found {
		return "", fmt.Errorf("client not found: %v", clientID)
	}
	return addSessionLocked(client, fingerprint)
}

// VerifyPasswordAndAddSession checks the password without holding a client
// lock, then re-acquires the write lock and confirms the live hash is still
// the one verified before inserting a session. A rotation that finishes during
// the comparison therefore leaves no session for the old password.
func VerifyPasswordAndAddSession(
	clientID crypt.ID,
	password crypt.Key,
	hashedFingerprint crypt.Hash,
) (*model.Client, crypt.Key, error) {
	storedHash, found := clientPasswordHashCopy(clientID)
	if !found {
		return nil, "", ErrClientNotFound
	}
	if !comparePasswordOffLock(password, storedHash) {
		return nil, "", ErrAuthentication
	}

	defer lockClientsWrite()()
	client, unchanged := getClientWithPasswordHashLocked(clientID, storedHash)
	if client == nil {
		return nil, "", ErrClientNotFound
	}
	if !unchanged {
		return nil, "", ErrAuthentication
	}
	key, err := addSessionLocked(client, hashedFingerprint)
	if err != nil {
		return nil, "", err
	}
	return client.Clone(), key, nil
}

// VerifyPassword checks a password off-lock and then re-checks the live hash
// under a short client read lock before returning a copy. It creates no
// session, for callers that only need an authorization decision.
func VerifyPassword(clientID crypt.ID, password crypt.Key) (*model.Client, error) {
	storedHash, found := clientPasswordHashCopy(clientID)
	if !found {
		return nil, ErrClientNotFound
	}
	if !comparePasswordOffLock(password, storedHash) {
		return nil, ErrAuthentication
	}

	defer lockClientsRead()()
	client, unchanged := getClientWithPasswordHashLocked(clientID, storedHash)
	if client == nil {
		return nil, ErrClientNotFound
	}
	if !unchanged {
		return nil, ErrAuthentication
	}
	return client.Clone(), nil
}

// VerifyEnhancedAdminAuthority authorizes an enhanced admin action against the
// live client that owns sessionKey. The slow password comparison runs off-lock;
// its result is only used after a final write-locked section has re-checked the
// live password hash, session (including expiry and fingerprint) and role.
// The email comes from that one live snapshot for both success and failure, so
// GDPR access records name the same client. A completely unknown session key
// returns an empty identity. No session is created.
func VerifyEnhancedAdminAuthority(password crypt.Key, sessionKey crypt.Key, fingerprint string) (string, error) {
	credentials, found := sessionCredentialsCopy(sessionKey)
	if !found {
		return "", ErrAuthentication
	}
	passwordMatches := comparePasswordOffLock(password, credentials.passwordHash)

	defer lockClientsWrite()()
	sessionClient, found := getClientBySessionLocked(sessionKey)
	if !found {
		// The session was revoked while the password was checked. The key was
		// known when the request started, so keep that snapshot's identity.
		return credentials.email, ErrAuthentication
	}
	if sessionClient.Id != credentials.clientID {
		return sessionClient.Email, ErrAuthentication
	}
	client, unchanged := getClientWithPasswordHashLocked(credentials.clientID, credentials.passwordHash)
	if client == nil {
		return sessionClient.Email, ErrClientNotFound
	}
	if !passwordMatches || !unchanged || client.Email != sessionClient.Email {
		return client.Email, ErrAuthentication
	}
	authorized, err := authenticateSessionLocked(sessionKey, fingerprint)
	if err != nil || authorized == nil || authorized.Id != client.Id {
		return client.Email, ErrAuthentication
	}
	if client.Role != "admin" {
		return client.Email, ErrAuthentication
	}
	return client.Email, nil
}

func authenticateSessionLocked(sessionKey crypt.Key, resumeFingerprint string) (*model.Client, error) {
	client, found := getClientBySessionLocked(sessionKey)
	if !found {
		return nil, fmt.Errorf("no session matching key found: %v", sessionKey)
	}
	session, found := client.Sessions[sessionKey]
	if !found {
		return client, fmt.Errorf("no session matching key found: %v", sessionKey)
	}
	if utils.EpochNow() >= session.ExpiresDt {
		removeSessionLocked(client, sessionKey)
		return client, fmt.Errorf("session expired: %v", sessionKey)
	}
	if c.GetConfig().EXTRA_STRICT_SESSIONS && !fingerprintMatchLocked(resumeFingerprint, client, sessionKey) {
		removeSessionLocked(client, sessionKey)
		return client, fmt.Errorf("fingerprint doesn't match stored fingerprint")
	}
	if err := cullExpiredSessionsLocked(client); err != nil {
		return client, err
	}
	return client, nil
}

func fingerprintMatchLocked(resumeFingerprint string, client *model.Client, sessionKey crypt.Key) bool {
	storedFingerprint := client.Sessions[sessionKey].Fingerprint
	return crypt.CompareToHash(resumeFingerprint, storedFingerprint)
}

func cullExpiredSessionsLocked(client *model.Client) error {
	now := utils.EpochNow()
	for key, session := range client.Sessions {
		if now < session.ExpiresDt {
			continue
		}
		removeSessionLocked(client, key)
	}
	return nil
}

func clearSessionsLocked(client *model.Client) {
	for key := range client.Sessions {
		delete(clients.BySession, key)
	}
	client.Sessions = make(map[crypt.Key]model.Session)
}

func removeSessionLocked(client *model.Client, sessionKey crypt.Key) {
	delete(client.Sessions, sessionKey)
	delete(clients.BySession, sessionKey)
}

func RemoveSession(sessionKey crypt.Key) error {
	defer lockClientsWrite()()
	client, found := getClientBySessionLocked(sessionKey)
	if !found {
		return fmt.Errorf("session remove error: session not found")
	}
	removeSessionLocked(client, sessionKey)
	return nil
}
