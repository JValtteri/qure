package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/utils"
)

func TestConcurrentRegistrationCreatesOneClientAndSession(t *testing.T) {
	state.ResetClients()
	t.Cleanup(state.ResetClients)

	email := "concurrent-register@example.com"
	body := utils.UnloadJSON(ware.RegisterRequest{
		User:     email,
		Password: crypt.Key("password"),
		HashPrint: crypt.GenerateHash("0.0.0.0"),
	})

	responses := make([]ware.RegistrationResponse, 2)
	start := make(chan struct{}, len(responses))
	var wg sync.WaitGroup
	for i := range responses {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			responses[i], responses[i].SessionKey = postAPISession[ware.RegistrationResponse](t, registerUser, body)
		}(i)
	}
	for range responses {
		start <- struct{}{}
	}
	wg.Wait()

	var key crypt.Key
	successes := 0
	for _, response := range responses {
		if response.Error == "" && response.SessionKey != "" {
			successes++
			key = response.SessionKey
		}
	}
	if successes != 1 {
		t.Fatalf("Expected exactly one successful registration, got %d: %+v", successes, responses)
	}

	client, found := state.GetClientByEmail(email)
	if !found {
		t.Fatalf("Expected one client for %q, got none", email)
	}
	if len(client.Sessions) != 1 {
		t.Fatalf("Expected exactly one session, got %d", len(client.Sessions))
	}
	if _, found := state.GetClientBySession(key); !found {
		t.Fatalf("Expected winning session key to resolve to a client")
	}
	auth := postAPI[ware.Authentication](t, authenticateSession,
		utils.UnloadJSON(ware.AuthenticateRequest{SessionKey: key, Fingerprint: "0.0.0.0"}))
	if !auth.Authenticated {
		t.Fatalf("Expected winning session to authenticate, got %+v", auth)
	}
}

func TestConcurrentPasswordChangesRotateToSingleSession(t *testing.T) {
	state.ResetClients()
	t.Cleanup(state.ResetClients)

	user := "concurrent-change@example.com"
	oldPassword := crypt.Key("password")
	newPassword := crypt.Key("new-password")
	fingerprint := "0.0.0.0"
	hashPrint := crypt.GenerateHash(fingerprint)

	registration, registrationKey := postAPISession[ware.RegistrationResponse](t, registerUser,
		utils.UnloadJSON(ware.RegisterRequest{User: user, Password: oldPassword, HashPrint: hashPrint}))
	if registration.Error != "" {
		t.Fatalf("Could not register user: %s", registration.Error)
	}
	registration.SessionKey = registrationKey

	oldKeys := []crypt.Key{registration.SessionKey}
	for i := 0; i < 2; i++ {
		auth, authKey := postAPISession[ware.Authentication](t, loginUser,
			utils.UnloadJSON(ware.LoginRequest{User: user, Password: oldPassword, HashPrint: hashPrint}))
		auth.SessionKey = authKey
		if !auth.Authenticated {
			t.Fatalf("Could not create old session: %+v", auth)
		}
		oldKeys = append(oldKeys, auth.SessionKey)
	}

	body := utils.UnloadJSON(ware.PasswordChangeRequest{
		User:        user,
		SessionKey:  registration.SessionKey,
		Fingerprint: fingerprint,
		HashPrint:   hashPrint,
		Password:    oldPassword,
		NewPassword: newPassword,
	})

	const attempts = 6
	responses := make([]ware.PasswordChangeResponse, attempts)
	start := make(chan struct{}, attempts)
	var wg sync.WaitGroup
	for i := range responses {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			responses[i], responses[i].SessionKey = postAPISession[ware.PasswordChangeResponse](t, changePassword, body)
		}(i)
	}
	for range responses {
		start <- struct{}{}
	}
	wg.Wait()

	var newKey crypt.Key
	successes := 0
	for _, response := range responses {
		if response.Success && response.SessionKey != "" {
			successes++
			newKey = response.SessionKey
		}
	}
	if successes != 1 {
		t.Fatalf("Expected exactly one successful password change, got %d: %+v", successes, responses)
	}

	client, found := state.GetClientByEmail(user)
	if !found {
		t.Fatalf("Expected client %q after password change", user)
	}
	if len(client.Sessions) != 1 {
		t.Fatalf("Expected exactly one session after password change, got %d", len(client.Sessions))
	}
	if _, found := client.Sessions[newKey]; !found {
		t.Fatalf("Expected new session to belong to the client")
	}
	for _, oldKey := range oldKeys {
		if _, found := state.GetClientBySession(oldKey); found {
			t.Fatalf("Old session %q is still valid", oldKey)
		}
	}

	auth := postAPI[ware.Authentication](t, authenticateSession,
		utils.UnloadJSON(ware.AuthenticateRequest{SessionKey: newKey, Fingerprint: fingerprint}))
	if !auth.Authenticated {
		t.Fatalf("Expected new session to authenticate, got %+v", auth)
	}
	newLogin := postAPI[ware.Authentication](t, loginUser,
		utils.UnloadJSON(ware.LoginRequest{User: user, Password: newPassword, HashPrint: hashPrint}))
	if !newLogin.Authenticated {
		t.Fatalf("Expected login with new password, got %+v", newLogin)
	}
	oldLogin := postAPI[ware.Authentication](t, loginUser,
		utils.UnloadJSON(ware.LoginRequest{User: user, Password: oldPassword, HashPrint: hashPrint}))
	if oldLogin.Authenticated {
		t.Fatalf("Old password should no longer authenticate: %+v", oldLogin)
	}
}

func TestConcurrentSessionResumeSurvivesExpiryCulling(t *testing.T) {
	state.ResetClients()
	t.Cleanup(state.ResetClients)

	previousConfig := c.GetConfig()
	shortLived := previousConfig
	shortLived.MAX_SESSION_AGE = 2
	loadTestConfig(t, shortLived)
	t.Cleanup(func() { loadTestConfig(t, previousConfig) })

	user := "cull-resume@example.com"
	fingerprint := "0.0.0.0"
	hashPrint := crypt.GenerateHash(fingerprint)
	registration, expiredKey := postAPISession[ware.RegistrationResponse](t, registerUser,
		utils.UnloadJSON(ware.RegisterRequest{User: user, Password: crypt.Key("password"), HashPrint: hashPrint}))
	if registration.Error != "" {
		t.Fatalf("Could not register user: %s", registration.Error)
	}

	time.Sleep(3 * time.Second)
	login, liveKey := postAPISession[ware.Authentication](t, loginUser,
		utils.UnloadJSON(ware.LoginRequest{User: user, Password: crypt.Key("password"), HashPrint: hashPrint}))
	if !login.Authenticated {
		t.Fatalf("Could not create live session: %+v", login)
	}

	keys := []crypt.Key{expiredKey}
	for i := 0; i < 16; i++ {
		keys = append(keys, liveKey)
	}
	responses := make([]ware.Authentication, len(keys))
	start := make(chan struct{}, len(keys))
	var wg sync.WaitGroup
	for i, key := range keys {
		wg.Add(1)
		go func(i int, key crypt.Key) {
			defer wg.Done()
			<-start
			responses[i] = postAPI[ware.Authentication](t, authenticateSession,
				utils.UnloadJSON(ware.AuthenticateRequest{SessionKey: key, Fingerprint: fingerprint}))
		}(i, key)
	}
	for range keys {
		start <- struct{}{}
	}
	wg.Wait()

	if responses[0].Authenticated {
		t.Fatalf("Expired session should not authenticate: %+v", responses[0])
	}
	for i, response := range responses[1:] {
		if !response.Authenticated {
			t.Fatalf("Live session %d should authenticate: %+v", i, response)
		}
	}
	if _, found := state.GetClientBySession(liveKey); !found {
		t.Fatalf("Live session was removed by expiry culling")
	}
	if _, found := state.GetClientBySession(expiredKey); found {
		t.Fatalf("Expired session is still indexed")
	}
	client, found := state.GetClientByEmail(user)
	if !found {
		t.Fatalf("Expected client %q", user)
	}
	if _, found := client.Sessions[liveKey]; !found {
		t.Fatalf("Live session is missing from client")
	}
}

func loadTestConfig(t *testing.T, cfg c.Config) {
	t.Helper()
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("Could not marshal test config: %v", err)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("Could not write test config: %v", err)
	}
	loadConfigAndInitHash(path)
}

func postAPI[R any](t *testing.T, handler http.HandlerFunc, body string) R {
	t.Helper()
	response, _ := postAPISession[R](t, handler, body)
	return response
}

// postAPISession also returns the session key the response set as a cookie,
// or "" when it set none.
func postAPISession[R any](t *testing.T, handler http.HandlerFunc, body string) (R, crypt.Key) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, "/api", strings.NewReader(body))
	if err != nil {
		t.Fatalf("Could not build request: %v", err)
	}
	recorder := httptest.NewRecorder()
	handler(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("Unexpected status %d: %s", recorder.Code, recorder.Body.String())
	}
	var response R
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("Could not decode response %q: %v", recorder.Body.String(), err)
	}
	var key crypt.Key
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == "sessionKey" {
			key = crypt.Key(cookie.Value)
		}
	}
	return response, key
}
