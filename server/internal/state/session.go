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
	// ErrEmailNotUnique identifies an email that already has an account.
	ErrEmailNotUnique = errors.New("error: client email not unique")
	// ErrNotTemporary identifies a conversion of an account that is not temporary.
	ErrNotTemporary = errors.New("account is not temporary")
	// ErrPasswordRequired identifies a conversion that must also set a new
	// password, because the account still has its generated one.
	ErrPasswordRequired = errors.New("a new password is required")
)

// passwordCompared is a production no-op seam. It exists only so tests can
// coordinate, through channels alone, the point between an off-lock password
// comparison and the caller's locked re-check. There is no other public seam
// that can pause that interval without reaching into state internals, and no
// production behaviour depends on the hook.
var passwordCompared = func() {}

// Credentials bundles the fields supplied with an enhanced state operation.
// State owns the type so middleware can pass its request fields without state
// importing middleware. User is the target account for deletion; the authority
// check identifies the acting client from the session instead.
type Credentials struct {
	User        string
	SessionKey  crypt.Key
	Fingerprint string
	Password    crypt.Key
}

// CredentialsSnapshot is a short-lived copy of the identity and stored hash
// needed for an off-lock password comparison. Acting on it requires a live
// re-check under a client lock, because the hash may change after the copy.
type CredentialsSnapshot struct {
	ClientID     crypt.ID
	Email        string
	PasswordHash crypt.Hash
}

// CheckPasswordByClientID takes a short client read lock to copy the stored
// hash, releases it, then compares the password off-lock. The caller MUST
// re-check the live hash under a client lock (see recheckPasswordLocked)
// before using the result.
func CheckPasswordByClientID(clientID crypt.ID, password crypt.Key) (CredentialsSnapshot, bool, error) {
	unlock := lockClientsRead()
	client, found := getClientByIDLocked(clientID)
	if !found {
		unlock()
		return CredentialsSnapshot{}, false, ErrClientNotFound
	}
	snapshot := credentialsSnapshotLocked(client)
	unlock()
	matches, err := comparePasswordOffLock(password, snapshot.PasswordHash)
	return snapshot, matches, err
}

// CheckPasswordBySessionKey takes a short client read lock to resolve the
// session and copy its client's stored hash, releases it, then compares the
// password off-lock. The caller MUST re-check the live hash under a client
// lock before using the result.
func CheckPasswordBySessionKey(sessionKey crypt.Key, password crypt.Key) (CredentialsSnapshot, bool, error) {
	unlock := lockClientsRead()
	client, found := getClientBySessionLocked(sessionKey)
	if !found {
		unlock()
		return CredentialsSnapshot{}, false, ErrClientNotFound
	}
	snapshot := credentialsSnapshotLocked(client)
	unlock()
	matches, err := comparePasswordOffLock(password, snapshot.PasswordHash)
	return snapshot, matches, err
}

// credentialsSnapshotLocked copies from a live client. It takes no lock: the
// caller must hold the client lock.
func credentialsSnapshotLocked(client *model.Client) CredentialsSnapshot {
	return CredentialsSnapshot{
		ClientID:     client.Id,
		Email:        client.Email,
		PasswordHash: client.Password,
	}
}

// comparePasswordOffLock compares a password against a copied hash without
// holding any state lock. Call passwordCompared afterwards so tests can pause
// between the comparison and the caller's locked re-check. A comparison that
// found no free Argon2id slot returns crypt.ErrBusy and no match.
func comparePasswordOffLock(password crypt.Key, copiedHash crypt.Hash) (bool, error) {
	match, err := crypt.CompareToHash(password, copiedHash)
	passwordCompared()
	return match, err
}

// clientWithStoredHashLocked reads the live client under the caller's client
// lock and reports whether its stored password hash is still the copied one.
// The string comparison is cheap enough for the re-check after an off-lock
// compare. It takes no lock itself.
func clientWithStoredHashLocked(snapshot CredentialsSnapshot) (*model.Client, bool) {
	client, found := getClientByIDLocked(snapshot.ClientID)
	if !found {
		return nil, false
	}
	return client, client.Password == snapshot.PasswordHash
}

// recheckPasswordLocked validates an off-lock comparison against the live
// stored hash. It takes no lock: the caller must hold the client lock.
func recheckPasswordLocked(snapshot CredentialsSnapshot) (*model.Client, error) {
	client, storedHashUnchanged := clientWithStoredHashLocked(snapshot)
	if client == nil {
		return nil, ErrClientNotFound
	}
	if !storedHashUnchanged {
		return nil, ErrAuthentication
	}
	return client, nil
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
	newSessionFingerprint crypt.FingerprintHash,
	currentPassword crypt.Key,
	newPassword crypt.Key,
) (crypt.Key, error) {
	newHash, err := crypt.GenerateHash(newPassword)
	if err != nil {
		return "", err
	}
	defer lockClientsWrite()()

	client, found := getClientByEmailLocked(user)
	if !found {
		return "", ErrClientNotFound
	}
	sessionClient, err := authenticateSessionLocked(sessionKey, resumeFingerprint)
	if err != nil {
		if errors.Is(err, crypt.ErrBusy) {
			return "", err
		}
		return "", ErrAuthentication
	}
	// The session must belong to the account being changed: a valid session
	// for one account does not authorize changing another's password.
	if sessionClient == nil || sessionClient.Id != client.Id {
		return "", ErrAuthentication
	}
	matches, err := crypt.CompareToHash(currentPassword, client.Password)
	if err != nil {
		return "", err
	}
	if !matches {
		return "", ErrAuthentication
	}

	// Generate the replacement key before changing anything. Once the key
	// exists, the rest of the rotation cannot fail.
	key, err := createSessionKey()
	if err != nil {
		return "", fmt.Errorf("error creating key: %v", err)
	}
	client.Password = newHash
	client.PasswordChosen = true
	clearSessionsLocked(client)
	appendSessionLocked(client, key, newSessionFingerprint)
	return key, nil
}

// ConvertTemporaryClient turns the session client's temporary account into a
// normal account that never expires, like a newly registered one. The session
// must belong to user. While the account still has its generated password,
// newPassword is required and replaces it in the same transaction, and the
// client's sessions are replaced with one new session, as in a password
// change; the returned key is that new session. With a password the user has
// chosen, newPassword is ignored and the session is kept and returned.
func ConvertTemporaryClient(
	user string,
	sessionKey crypt.Key,
	resumeFingerprint string,
	newSessionFingerprint crypt.FingerprintHash,
	newPassword crypt.Key,
) (crypt.Key, error) {
	// The slow hash is made before the lock, and only when a password was
	// sent; whether it is needed is decided under the lock.
	var newHash crypt.Hash
	if newPassword != "" {
		hash, err := crypt.GenerateHash(newPassword)
		if err != nil {
			return "", err
		}
		newHash = hash
	}
	defer lockClientsWrite()()

	client, found := getClientByEmailLocked(user)
	if !found {
		return "", ErrClientNotFound
	}
	sessionClient, err := authenticateSessionLocked(sessionKey, resumeFingerprint)
	if err != nil {
		if errors.Is(err, crypt.ErrBusy) {
			return "", err
		}
		return "", ErrAuthentication
	}
	if sessionClient == nil || sessionClient.Id != client.Id {
		return "", ErrAuthentication
	}
	if !client.IsTemporary {
		return "", ErrNotTemporary
	}
	if client.PasswordChosen {
		convertClientLocked(client)
		return sessionKey, nil
	}
	if newHash == "" {
		return "", ErrPasswordRequired
	}
	key, err := createSessionKey()
	if err != nil {
		return "", fmt.Errorf("error creating key: %v", err)
	}
	client.Password = newHash
	client.PasswordChosen = true
	convertClientLocked(client)
	clearSessionsLocked(client)
	appendSessionLocked(client, key, newSessionFingerprint)
	return key, nil
}

// convertClientLocked makes the client a normal account. It requires the
// client write lock.
func convertClientLocked(client *model.Client) {
	client.IsTemporary = false
	client.ExpiresDt = calculateExpiration(false)
}

func AddSession(
	clientID crypt.ID,
	role string,
	email string,
	temp bool,
	fingerprint crypt.FingerprintHash,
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
	hashedFingerprint crypt.FingerprintHash,
) (*model.Client, crypt.Key, error) {
	snapshot, matches, err := CheckPasswordByClientID(clientID, password)
	if err != nil {
		return nil, "", err
	}
	if !matches {
		return nil, "", ErrAuthentication
	}

	defer lockClientsWrite()()
	client, err := recheckPasswordLocked(snapshot)
	if err != nil {
		return nil, "", err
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
	snapshot, matches, err := CheckPasswordByClientID(clientID, password)
	if err != nil {
		return nil, err
	}
	if !matches {
		return nil, ErrAuthentication
	}

	defer lockClientsRead()()
	client, err := recheckPasswordLocked(snapshot)
	if err != nil {
		return nil, err
	}
	return client.Clone(), nil
}

// VerifyEnhancedAdminAuthority authorizes an enhanced admin action against the
// live client that owns the supplied session. The slow password comparison runs
// off-lock; its result is only used after a final write-locked section has
// re-checked the live password hash, session (including expiry and fingerprint)
// and role. The email comes from that one live snapshot for both success and
// failure, so GDPR access records name the same client. Empty identity is used
// only when the session key resolves to no client at all: there is no actor to
// name in that case, and the target account is never substituted for the actor.
// No session is created.
func VerifyEnhancedAdminAuthority(credentials Credentials) (string, error) {
	snapshot, passwordMatches, err := CheckPasswordBySessionKey(credentials.SessionKey, credentials.Password)
	if errors.Is(err, crypt.ErrBusy) {
		return snapshot.Email, err
	}
	if err != nil {
		return "", ErrAuthentication
	}

	defer lockClientsWrite()()
	sessionClient, found := getClientBySessionLocked(credentials.SessionKey)
	if !found {
		// The session was revoked while the password was checked. The key was
		// known when the request started, so keep that snapshot's identity.
		return snapshot.Email, ErrAuthentication
	}
	if sessionClient.Id != snapshot.ClientID {
		return sessionClient.Email, ErrAuthentication
	}
	client, storedHashUnchanged := clientWithStoredHashLocked(snapshot)
	if client == nil {
		return sessionClient.Email, ErrClientNotFound
	}
	if !passwordMatches || !storedHashUnchanged || client.Email != sessionClient.Email {
		return client.Email, ErrAuthentication
	}
	authorized, err := authenticateSessionLocked(credentials.SessionKey, credentials.Fingerprint)
	if errors.Is(err, crypt.ErrBusy) {
		return client.Email, err
	}
	if err != nil || authorized == nil || authorized.Id != client.Id {
		return client.Email, ErrAuthentication
	}
	// Enhanced admin authority always checks the fingerprint against this
	// client's stored session, even when EXTRA_STRICT_SESSIONS is off. Other
	// session paths keep their existing config-driven fingerprint behaviour.
	fingerprintMatches, err := sessionFingerprintMatchesLocked(client, credentials.SessionKey, credentials.Fingerprint)
	if err != nil {
		return client.Email, err
	}
	if !fingerprintMatches {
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
	if c.GetConfig().EXTRA_STRICT_SESSIONS {
		matches, err := sessionFingerprintMatchesLocked(client, sessionKey, resumeFingerprint)
		if err != nil {
			// Busy checking a legacy hash: refuse this request but keep the
			// session, which did nothing wrong.
			return client, err
		}
		if !matches {
			removeSessionLocked(client, sessionKey)
			return client, fmt.Errorf("fingerprint doesn't match stored fingerprint")
		}
	} else {
		upgradeSessionFingerprintLocked(client, sessionKey, resumeFingerprint)
	}
	if err := cullExpiredSessionsLocked(client); err != nil {
		return client, err
	}
	return client, nil
}

// sessionFingerprintMatchesLocked compares a request fingerprint with the one
// stored for the session. A matching legacy (Argon2id) hash costs one Argon2id
// comparison and is then re-stored in the HMAC format, so the session's later
// checks are cheap. It requires the client write lock.
func sessionFingerprintMatchesLocked(client *model.Client, sessionKey crypt.Key, fingerprint string) (bool, error) {
	session := client.Sessions[sessionKey]
	matches, legacy, err := crypt.CompareFingerprint(fingerprint, session.Fingerprint)
	if err != nil {
		return false, err
	}
	if matches && legacy {
		restoreSessionFingerprintLocked(client, sessionKey, fingerprint)
	}
	return matches, nil
}

// upgradeSessionFingerprintLocked re-stores a fingerprint hash made before the
// HMAC scheme. With EXTRA_STRICT_SESSIONS off the fingerprint is not checked,
// so a session from before the upgrade keeps working and simply takes the
// current fingerprint. It requires the client write lock.
func upgradeSessionFingerprintLocked(client *model.Client, sessionKey crypt.Key, fingerprint string) {
	if crypt.IsCurrentFingerprintHash(client.Sessions[sessionKey].Fingerprint) {
		return
	}
	restoreSessionFingerprintLocked(client, sessionKey, fingerprint)
}

// restoreSessionFingerprintLocked stores the session's fingerprint as a
// current (HMAC) hash. It requires the client write lock.
func restoreSessionFingerprintLocked(client *model.Client, sessionKey crypt.Key, fingerprint string) {
	session := client.Sessions[sessionKey]
	session.Fingerprint = crypt.HashFingerprint(fingerprint)
	client.Sessions[sessionKey] = session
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
