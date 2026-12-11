package server

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JValtteri/qure/server/internal/clientip"
)

func proxiedRequest(peer, forwardedFor string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/api/user/login", nil)
	request.RemoteAddr = peer
	request.Header.Set("User-Agent", "test-browser")
	if forwardedFor != "" {
		request.Header.Set("X-Forwarded-For", forwardedFor)
	}
	return request
}

func TestFingerprintUsesClientIPBehindTrustedProxy(t *testing.T) {
	t.Cleanup(clientip.SetTrustedProxiesForTest("127.0.0.1"))
	first := Fingerprint(proxiedRequest("127.0.0.1:40000", "198.51.100.1"))
	second := Fingerprint(proxiedRequest("127.0.0.1:40001", "198.51.100.2"))
	if first == second {
		t.Errorf("Expected clients with different IPs behind the proxy to get different fingerprints")
	}
	if !strings.Contains(first, "198.51.100.1") || strings.Contains(first, "127.0.0.1") {
		t.Errorf("Expected fingerprint to contain the client IP and not the proxy's, got %q", first)
	}
}

func TestFingerprintIgnoresForwardedForFromUntrustedPeer(t *testing.T) {
	plain := Fingerprint(proxiedRequest("203.0.113.9:40000", ""))
	spoofed := Fingerprint(proxiedRequest("203.0.113.9:40001", "198.51.100.1"))
	if plain != spoofed {
		t.Errorf("Expected X-Forwarded-For from an untrusted peer to be ignored: %q vs %q", plain, spoofed)
	}
}

func TestStartupConfiguresTrustedProxies(t *testing.T) {
	writeConfig := func(body string) string {
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatalf("Could not write test config: %v", err)
		}
		return path
	}
	loadConfigAndInitHash(writeConfig(`{"TRUSTED_PROXIES": ["127.0.0.1"]}`))
	t.Cleanup(func() { loadConfigAndInitHash(writeConfig(`{"TRUSTED_PROXIES": []}`)) })

	if got := clientip.ClientIP(proxiedRequest("127.0.0.1:40000", "198.51.100.7")); got != "198.51.100.7" {
		t.Errorf("Expected the configured proxy to be trusted at startup, got client IP %q", got)
	}
}

func TestRejectedRequestLogNamesClientBehindTrustedProxy(t *testing.T) {
	t.Cleanup(clientip.SetTrustedProxiesForTest("127.0.0.1"))
	var logs bytes.Buffer
	previousWriter := log.Writer()
	previousFlags := log.Flags()
	log.SetOutput(&logs)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(previousWriter)
		log.SetFlags(previousFlags)
	})

	body := `{"user":"alice","password":"hunter2","extra":1}`
	request := httptest.NewRequest(http.MethodPost, "/api/user/login", strings.NewReader(body))
	request.RemoteAddr = "127.0.0.1:40000"
	request.Header.Set("X-Forwarded-For", "198.51.100.7")
	loginUser(httptest.NewRecorder(), request)

	line := logs.String()
	if !strings.Contains(line, "remote_ip=198.51.100.7") {
		t.Errorf("Expected the log line to name the client 198.51.100.7, got %q", line)
	}
}
