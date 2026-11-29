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

// VerifyPasswordAndAddSession re-reads the client by ID, checks the password
// against the live hash, and inserts the session while holding one client
// write lock. A password change cannot interleave between the check and the
// insert, so a login that started with an old password cannot create a session
// after that password was rotated.
func VerifyPasswordAndAddSession(
	clientID crypt.ID,
	password crypt.Key,
	hashedFingerprint crypt.Hash,
) (*model.Client, crypt.Key, error) {
	defer lockClientsWrite()()
	client, found := getClientByIDLocked(clientID)
	if !found {
		return nil, "", ErrClientNotFound
	}
	if !crypt.CompareToHash(password, client.Password) {
		return nil, "", ErrAuthentication
	}
	key, err := addSessionLocked(client, hashedFingerprint)
	if err != nil {
		return nil, "", err
	}
	return client.Clone(), key, nil
}

// VerifyPassword checks a password against the client's live hash under one
// client read lock. It creates no session, for callers that only need an
// authorization decision rather than a new login.
func VerifyPassword(clientID crypt.ID, password crypt.Key) (*model.Client, error) {
	defer lockClientsRead()()
	client, found := getClientByIDLocked(clientID)
	if !found {
		return nil, ErrClientNotFound
	}
	if !crypt.CompareToHash(password, client.Password) {
		return nil, ErrAuthentication
	}
	return client.Clone(), nil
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
