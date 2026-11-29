package middleware

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state"
)

func TestEnhancedAdminActionRejectsWrongFingerprint(t *testing.T) {
	state.ResetClients()
	t.Cleanup(state.ResetClients)
	setStrictSessionsForTest(t, true)

	const adminEmail = "enhanced-admin-mw@example.com"
	const password = "admin-password"
	const fingerprint = "correct-print"
	const targetEmail = "enhanced-target-mw@example.com"

	if _, err := state.NewClient("admin", adminEmail, crypt.Key(password), false); err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	auth := Login(LoginRequest{
		User:      adminEmail,
		Password:  crypt.Key(password),
		HashPrint: crypt.GenerateHash(fingerprint),
	})
	if !auth.Authenticated {
		t.Fatalf("admin login failed: %v", auth.Error)
	}
	if _, err := state.NewClient("guest", targetEmail, crypt.Key("target-password"), false); err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	resp := AdminChangeUserRole(RoleChangeRequest{
		User:        targetEmail,
		Role:        "staff",
		SessionKey:  auth.SessionKey,
		Fingerprint: "wrong-print",
		HashPrint:   crypt.GenerateHash("wrong-print"),
		Password:    crypt.Key(password),
	})
	if resp.Success || resp.Error == "" {
		t.Fatalf("mismatched fingerprint authorized the role change: %+v", resp)
	}
	target, found := state.GetClientByEmail(targetEmail)
	if !found || target.Role != "guest" {
		t.Fatalf("role changed despite mismatched fingerprint: %+v", target)
	}
}

type capturedAdminLogs struct {
	mu      sync.Mutex
	lines   []string
	newLine chan string
}

func (l *capturedAdminLogs) Write(p []byte) (int, error) {
	line := string(p)
	l.mu.Lock()
	l.lines = append(l.lines, line)
	l.mu.Unlock()
	select {
	case l.newLine <- line:
	default:
	}
	return len(p), nil
}

func (l *capturedAdminLogs) drain() []string {
	var lines []string
	for {
		select {
		case line := <-l.newLine:
			lines = append(lines, line)
		default:
			return lines
		}
	}
}

func gdprIdentity(t *testing.T, line string) string {
	t.Helper()
	const prefix = "[GDPR]: '"
	start := strings.Index(line, prefix)
	if start < 0 {
		t.Fatalf("not a GDPR access line: %q", line)
	}
	rest := line[start+len(prefix):]
	end := strings.Index(rest, "'")
	if end < 0 {
		t.Fatalf("GDPR line has no identity: %q", line)
	}
	return rest[:end]
}

func TestEnhancedAdminActionsUseSameGdprIdentity(t *testing.T) {
	const adminEmail = "gdpr-admin@example.com"
	const password = "admin-password"
	const targetEmail = "gdpr-target@example.com"
	const fingerprint = "gdpr-print"

	cases := []struct {
		name string
		run  func(password crypt.Key, sessionKey crypt.Key, fingerprint string)
	}{
		{
			name: "list reservations",
			run: func(password crypt.Key, sessionKey crypt.Key, fingerprint string) {
				AdminListUserReservatoions(EnhancedUserRequest{
					User:        targetEmail,
					SessionKey:  sessionKey,
					Fingerprint: fingerprint,
					HashPrint:   crypt.GenerateHash(fingerprint),
					Password:    password,
				})
			},
		},
		{
			name: "change role",
			run: func(password crypt.Key, sessionKey crypt.Key, fingerprint string) {
				AdminChangeUserRole(RoleChangeRequest{
					User:        targetEmail,
					Role:        "staff",
					SessionKey:  sessionKey,
					Fingerprint: fingerprint,
					HashPrint:   crypt.GenerateHash(fingerprint),
					Password:    password,
				})
			},
		},
		{
			name: "remove user",
			run: func(password crypt.Key, sessionKey crypt.Key, fingerprint string) {
				AdminRemoveUser(EnhancedUserRequest{
					User:        targetEmail,
					SessionKey:  sessionKey,
					Fingerprint: fingerprint,
					HashPrint:   crypt.GenerateHash(fingerprint),
					Password:    password,
				})
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state.ResetClients()
			t.Cleanup(state.ResetClients)

			if _, err := state.NewClient("admin", adminEmail, crypt.Key(password), false); err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			auth := Login(LoginRequest{
				User:      adminEmail,
				Password:  crypt.Key(password),
				HashPrint: crypt.GenerateHash(fingerprint),
			})
			if !auth.Authenticated {
				t.Fatalf("admin login failed: %v", auth.Error)
			}
			if _, err := state.NewClient("guest", targetEmail, crypt.Key("target-password"), false); err != nil {
				t.Fatalf("NewClient: %v", err)
			}

			logs := &capturedAdminLogs{newLine: make(chan string, 64)}
			previousOutput := log.Writer()
			log.SetOutput(logs)
			t.Cleanup(func() { log.SetOutput(previousOutput) })

			tc.run(crypt.Key(password), auth.SessionKey, fingerprint)
			tc.run(crypt.Key("wrong-password"), auth.SessionKey, fingerprint)

			var gdprLines []string
			for _, line := range logs.drain() {
				if strings.Contains(line, "[GDPR]") {
					gdprLines = append(gdprLines, line)
				}
			}
			if len(gdprLines) != 2 {
				t.Fatalf("expected a success and a failure access record, got %q", gdprLines)
			}
			for i, line := range gdprLines {
				if identity := gdprIdentity(t, line); identity != adminEmail {
					t.Fatalf("GDPR record %d names %q, want %q: %q", i, identity, adminEmail, line)
				}
			}
			if strings.Contains(gdprLines[0], "[AUTHENTICATION FAILED]") {
				t.Fatalf("successful access was logged as a failure: %q", gdprLines[0])
			}
			if !strings.Contains(gdprLines[1], "[AUTHENTICATION FAILED]") {
				t.Fatalf("failed access was logged as a success: %q", gdprLines[1])
			}
		})
	}
}

// setStrictSessionsForTest changes the process-wide config before any admin
// action is started and restores it after the test.
func setStrictSessionsForTest(t *testing.T, enabled bool) {
	t.Helper()
	original := c.GetConfig().EXTRA_STRICT_SESSIONS
	configFile := filepath.Join(t.TempDir(), "config.json")
	write := func(value bool) {
		t.Helper()
		contents := fmt.Sprintf(`{"EXTRA_STRICT_SESSIONS": %t}`, value)
		if err := os.WriteFile(configFile, []byte(contents), 0o600); err != nil {
			t.Fatalf("write config: %v", err)
		}
		c.LoadConfig(configFile)
	}
	write(enabled)
	t.Cleanup(func() { write(original) })
}
