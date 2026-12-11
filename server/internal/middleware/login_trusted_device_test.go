package middleware

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/throttle"
)

const deviceTestMaxAge = 90 * 24 * time.Hour

// useTestTrustedDevices installs the test login throttle (3 failures, 10s
// base, 60s cap) and a trusted-device throttle allowing 2 failures, both on
// the same manual clock.
func useTestTrustedDevices(t *testing.T) *loginTestClock {
	t.Helper()
	clock := useTestLoginThrottle(t)
	t.Cleanup(SetTrustedDevicesForTest(throttle.New(throttle.Settings{
		MaxFailures: 2,
		BaseBackoff: 10 * time.Second,
		MaxBackoff:  60 * time.Second,
		MaxEntries:  100,
	}, clock.Now), clock.Now, deviceTestMaxAge))
	return clock
}

func loginWithDevice(email string, password crypt.Key, deviceToken string) Authentication {
	return LoginWithDevice(LoginRequest{User: email, Password: password, Fingerprint: "0.0.0.0"}, deviceToken)
}

// trustDevice logs in successfully and returns the device token it issued.
func trustDevice(t *testing.T, email string, password crypt.Key) string {
	t.Helper()
	auth := loginWithDevice(email, password, "")
	if !auth.Authenticated || auth.DeviceToken == "" {
		t.Fatalf("login as %v = %+v, want success with a device token", email, auth)
	}
	return auth.DeviceToken
}

// lockOut fails logins to email without a device token until the account
// throttle refuses it.
func lockOut(t *testing.T, email string) {
	t.Helper()
	for range 3 {
		login(email, "wrong-password")
	}
	if got := login(email, "wrong-password"); got.ErrorCode != errcode.TooManyAttempts {
		t.Fatalf("account %v not locked out: %+v", email, got)
	}
}

func assertThrottled(t *testing.T, auth Authentication) {
	t.Helper()
	if auth.Authenticated || auth.ErrorCode != errcode.TooManyAttempts {
		t.Errorf("login = %+v, want refused with %v", auth, errcode.TooManyAttempts)
	}
}

func TestSuccessfulLoginIssuesDeviceToken(t *testing.T) {
	useTestTrustedDevices(t)
	registerThrottleTestUser(t, "device-issue@example", "correct-password")

	if got := loginWithDevice("device-issue@example", "correct-password", ""); !got.Authenticated || got.DeviceToken == "" {
		t.Errorf("successful login = %+v, want a device token", got)
	}
	if strings.Contains(trustDevice(t, "device-issue@example", "correct-password"), "device-issue") {
		t.Errorf("device token reveals the email")
	}
}

func TestFailedAndThrottledLoginsIssueNoDeviceToken(t *testing.T) {
	useTestTrustedDevices(t)
	registerThrottleTestUser(t, "device-noissue@example", "correct-password")

	if got := loginWithDevice("device-noissue@example", "wrong-password", ""); got.DeviceToken != "" {
		t.Errorf("failed login issued a device token")
	}
	lockOut(t, "device-noissue@example")
	if got := loginWithDevice("device-noissue@example", "correct-password", ""); got.DeviceToken != "" {
		t.Errorf("throttled login issued a device token")
	}
}

func TestDeviceTokenBypassesAccountLockout(t *testing.T) {
	useTestTrustedDevices(t)
	registerThrottleTestUser(t, "device-bypass@example", "correct-password")
	token := trustDevice(t, "device-bypass@example", "correct-password")
	lockOut(t, "device-bypass@example")

	got := loginWithDevice("device-bypass@example", "correct-password", token)
	if !got.Authenticated {
		t.Fatalf("login with a trusted device during lockout = %+v, want success", got)
	}
	if got.DeviceToken == "" || got.DeviceToken == token {
		t.Errorf("login with a trusted device did not issue a fresh token")
	}
	// The real user's login does not reset the attacker's lockout.
	assertThrottled(t, login("device-bypass@example", "correct-password"))
}

func TestDeviceFailuresThrottledPerDevice(t *testing.T) {
	useTestTrustedDevices(t)
	registerThrottleTestUser(t, "device-fail@example", "correct-password")
	stolen := trustDevice(t, "device-fail@example", "correct-password")
	other := trustDevice(t, "device-fail@example", "correct-password")

	for range 2 {
		if got := loginWithDevice("device-fail@example", "wrong-password", stolen); !reflect.DeepEqual(got, Authentication{}) {
			t.Fatalf("wrong password with a device token = %+v, want the generic failure", got)
		}
	}
	assertThrottled(t, loginWithDevice("device-fail@example", "correct-password", stolen))

	// The device's failures did not count against the account...
	for range 2 {
		if got := login("device-fail@example", "wrong-password"); got.ErrorCode != "" {
			t.Fatalf("account throttled by device failures: %+v", got)
		}
	}
	if got := login("device-fail@example", "correct-password"); !got.Authenticated {
		t.Errorf("login without a device token = %+v, want success", got)
	}
	// ...nor against the account's other devices.
	if got := loginWithDevice("device-fail@example", "correct-password", other); !got.Authenticated {
		t.Errorf("login with another device token = %+v, want success", got)
	}
}

func TestDeviceThrottleBacksOffAndRecovers(t *testing.T) {
	clock := useTestTrustedDevices(t)
	registerThrottleTestUser(t, "device-recover@example", "correct-password")
	token := trustDevice(t, "device-recover@example", "correct-password")
	for range 2 {
		loginWithDevice("device-recover@example", "wrong-password", token)
	}
	assertThrottled(t, loginWithDevice("device-recover@example", "correct-password", token))

	clock.Advance(10 * time.Second)
	if got := loginWithDevice("device-recover@example", "correct-password", token); !got.Authenticated {
		t.Errorf("login after the device back-off = %+v, want success", got)
	}
}

// An unusable device token is ignored: the login gets exactly the reply it
// would get without one, and its failures count against the account.
func TestUnusableDeviceTokenIsIgnored(t *testing.T) {
	cases := map[string]func(t *testing.T, clock *loginTestClock, email string) string{
		"tampered": func(t *testing.T, _ *loginTestClock, email string) string {
			token := []byte(trustDevice(t, email, "correct-password"))
			middle := len(token) - 10 // inside the signature
			token[middle] ^= 'a' ^ 'b'
			return string(token)
		},
		"expired": func(t *testing.T, clock *loginTestClock, email string) string {
			token := trustDevice(t, email, "correct-password")
			clock.Advance(deviceTestMaxAge + time.Second)
			return token
		},
		"other account": func(t *testing.T, _ *loginTestClock, email string) string {
			other := "other-" + email
			registerThrottleTestUser(t, other, "correct-password")
			return trustDevice(t, other, "correct-password")
		},
		"garbage": func(*testing.T, *loginTestClock, string) string {
			return "garbage"
		},
	}
	for name, makeToken := range cases {
		t.Run(name, func(t *testing.T) {
			clock := useTestTrustedDevices(t)
			email := fmt.Sprintf("device-ignored-%s@example", strings.ReplaceAll(name, " ", "-"))
			registerThrottleTestUser(t, email, "correct-password")
			token := makeToken(t, clock, email)

			for range 3 {
				withToken := loginWithDevice(email, "wrong-password", token)
				if !reflect.DeepEqual(withToken, Authentication{}) {
					t.Fatalf("wrong password with an unusable token = %+v, want the generic failure", withToken)
				}
			}
			withToken := loginWithDevice(email, "correct-password", token)
			without := loginWithDevice(email, "correct-password", "")
			assertThrottled(t, withToken)
			if !reflect.DeepEqual(withToken, without) {
				t.Errorf("with unusable token %+v, without token %+v", withToken, without)
			}
		})
	}
}

func TestPasswordChangeRevokesDeviceTokens(t *testing.T) {
	useTestTrustedDevices(t)
	email := "device-change@example"
	reg := Register(RegisterRequest{User: email, Password: "correct-password", Fingerprint: "0.0.0.0"})
	token := trustDevice(t, email, "correct-password")
	changed := ChangePassword(PasswordChangeRequest{
		User: email, SessionKey: reg.SessionKey, Fingerprint: "0.0.0.0",
		Password: "correct-password", NewPassword: "new-password",
	})
	if !changed.Success {
		t.Fatalf("ChangePassword = %+v", changed)
	}
	lockOut(t, email)

	assertThrottled(t, loginWithDevice(email, "new-password", token))
}

func TestAdminPasswordResetRevokesDeviceTokens(t *testing.T) {
	useTestTrustedDevices(t)
	email := "device-reset@example"
	registerThrottleTestUser(t, email, "correct-password")
	token := trustDevice(t, email, "correct-password")
	client, _ := state.GetClientByEmail(email)
	if err := state.ResetClientPassword(client.Id, "reset-password"); err != nil {
		t.Fatalf("ResetClientPassword: %v", err)
	}
	lockOut(t, email)

	assertThrottled(t, loginWithDevice(email, "reset-password", token))
}

func TestAccountDeletionRevokesDeviceTokens(t *testing.T) {
	useTestTrustedDevices(t)
	email := "device-delete@example"
	reg := Register(RegisterRequest{User: email, Password: "correct-password", Fingerprint: "0.0.0.0"})
	token := trustDevice(t, email, "correct-password")
	removed := RemoveUser(EnhancedUserRequest{
		User: email, SessionKey: reg.SessionKey, Fingerprint: "0.0.0.0", Password: "correct-password",
	})
	if !removed.Success {
		t.Fatalf("RemoveUser = %+v", removed)
	}
	// Someone registers the email again, even with the same password.
	registerThrottleTestUser(t, email, "correct-password")
	lockOut(t, email)

	assertThrottled(t, loginWithDevice(email, "correct-password", token))
}

func TestFullAccountThrottleTableDoesNotRefuseTrustedDevice(t *testing.T) {
	clock := &loginTestClock{now: time.Unix(2_000_000, 0)}
	t.Cleanup(SetLoginThrottleForTest(throttle.New(throttle.Settings{
		MaxFailures: 3, BaseBackoff: 10 * time.Second, MaxBackoff: 60 * time.Second, MaxEntries: 2,
	}, clock.Now)))
	t.Cleanup(SetTrustedDevicesForTest(throttle.New(throttle.Settings{
		MaxFailures: 2, BaseBackoff: 10 * time.Second, MaxBackoff: 60 * time.Second, MaxEntries: 100,
	}, clock.Now), clock.Now, deviceTestMaxAge))
	email := "device-fulltable@example"
	registerThrottleTestUser(t, email, "correct-password")
	token := trustDevice(t, email, "correct-password")
	for i := range 2 {
		login(fmt.Sprintf("device-filler-%d@example", i), "wrong-password")
	}
	assertThrottled(t, login(email, "correct-password"))

	if got := loginWithDevice(email, "correct-password", token); !got.Authenticated {
		t.Errorf("trusted-device login with a full account table = %+v, want success", got)
	}
}

// An attacker with an account of their own can fill the device table with
// fresh tokens that each failed once. A device the table can't track is then
// treated as if it sent no token: the login takes the account path.
func TestFullDeviceThrottleTableFallsBackToAccountThrottle(t *testing.T) {
	clock := useTestLoginThrottle(t)
	t.Cleanup(SetTrustedDevicesForTest(throttle.New(throttle.Settings{
		MaxFailures: 2, BaseBackoff: 10 * time.Second, MaxBackoff: 60 * time.Second, MaxEntries: 2,
	}, clock.Now), clock.Now, deviceTestMaxAge))
	attacker := "device-filler-attacker@example"
	registerThrottleTestUser(t, attacker, "attacker-password")
	for range 2 {
		token := trustDevice(t, attacker, "attacker-password")
		loginWithDevice(attacker, "wrong-password", token)
	}
	victim := "device-filler-victim@example"
	registerThrottleTestUser(t, victim, "correct-password")
	token := trustDevice(t, victim, "correct-password")

	if got := loginWithDevice(victim, "correct-password", token); !got.Authenticated {
		t.Errorf("trusted-device login with a full device table = %+v, want success", got)
	}
	for range 3 {
		loginWithDevice(victim, "wrong-password", token)
	}
	assertThrottled(t, loginWithDevice(victim, "correct-password", ""))
}
