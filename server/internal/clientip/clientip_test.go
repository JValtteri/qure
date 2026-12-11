package clientip

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func request(peer string, headers map[string][]string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = peer
	for name, values := range headers {
		for _, value := range values {
			r.Header.Add(name, value)
		}
	}
	return r
}

func resolver(t *testing.T, proxies ...string) *Resolver {
	t.Helper()
	r, err := NewResolver(proxies)
	if err != nil {
		t.Fatalf("NewResolver(%q): %v", proxies, err)
	}
	return r
}

func TestNoTrustedProxiesUsesPeerAndIgnoresHeaders(t *testing.T) {
	r := resolver(t)
	got := r.ClientIP(request("203.0.113.9:4567", map[string][]string{
		"X-Forwarded-For": {"198.51.100.1"},
		"X-Real-IP":       {"198.51.100.2"},
	}))
	if got != "203.0.113.9" {
		t.Errorf("Expected peer 203.0.113.9, got %q", got)
	}
}

func TestUntrustedPeerCannotSpoofWithEitherHeader(t *testing.T) {
	r := resolver(t, "127.0.0.1", "10.0.0.0/8")
	for name, headers := range map[string]map[string][]string{
		"forwarded-for": {"X-Forwarded-For": {"198.51.100.1"}},
		"real-ip":       {"X-Real-IP": {"198.51.100.2"}},
		"both":          {"X-Forwarded-For": {"198.51.100.1, 10.0.0.1"}, "X-Real-IP": {"198.51.100.2"}},
	} {
		t.Run(name, func(t *testing.T) {
			got := r.ClientIP(request("203.0.113.9:4567", headers))
			if got != "203.0.113.9" {
				t.Errorf("Expected peer 203.0.113.9, got %q", got)
			}
		})
	}
}

func TestTrustedPeerUsesForwardedFor(t *testing.T) {
	r := resolver(t, "127.0.0.1")
	got := r.ClientIP(request("127.0.0.1:50000", map[string][]string{
		"X-Forwarded-For": {"198.51.100.7"},
	}))
	if got != "198.51.100.7" {
		t.Errorf("Expected 198.51.100.7, got %q", got)
	}
}

func TestRightMostUntrustedEntryWinsOverSpoofedLeftEntries(t *testing.T) {
	r := resolver(t, "127.0.0.1")
	// The client sent "1.2.3.4" itself; nginx appended the real peer.
	got := r.ClientIP(request("127.0.0.1:50000", map[string][]string{
		"X-Forwarded-For": {"1.2.3.4, 198.51.100.7"},
	}))
	if got != "198.51.100.7" {
		t.Errorf("Expected 198.51.100.7, got %q", got)
	}
}

func TestChainThroughSeveralTrustedProxies(t *testing.T) {
	r := resolver(t, "127.0.0.1", "172.16.0.0/12")
	got := r.ClientIP(request("127.0.0.1:50000", map[string][]string{
		"X-Forwarded-For": {"1.2.3.4, 198.51.100.7, 172.18.0.5", "172.18.0.9"},
	}))
	if got != "198.51.100.7" {
		t.Errorf("Expected 198.51.100.7, got %q", got)
	}
}

func TestIPv6PeerAndEntries(t *testing.T) {
	r := resolver(t, "::1", "fd00::/8")
	got := r.ClientIP(request("[::1]:50000", map[string][]string{
		"X-Forwarded-For": {"2001:db8::7, fd00::2"},
	}))
	if got != "2001:db8::7" {
		t.Errorf("Expected 2001:db8::7, got %q", got)
	}
}

func TestIPv4MappedPeerMatchesIPv4Range(t *testing.T) {
	r := resolver(t, "127.0.0.1")
	got := r.ClientIP(request("[::ffff:127.0.0.1]:50000", map[string][]string{
		"X-Forwarded-For": {"198.51.100.7"},
	}))
	if got != "198.51.100.7" {
		t.Errorf("Expected 198.51.100.7, got %q", got)
	}
}

func TestForwardedForFallbacks(t *testing.T) {
	r := resolver(t, "127.0.0.1", "10.0.0.0/8")
	for name, tc := range map[string]struct {
		headers map[string][]string
		want    string
	}{
		"missing, real-ip used":       {map[string][]string{"X-Real-IP": {"198.51.100.2"}}, "198.51.100.2"},
		"empty, real-ip ignored":      {map[string][]string{"X-Forwarded-For": {""}, "X-Real-IP": {"198.51.100.2"}}, "127.0.0.1"},
		"malformed, real-ip ignored":  {map[string][]string{"X-Forwarded-For": {"not-an-ip"}, "X-Real-IP": {"198.51.100.2"}}, "127.0.0.1"},
		"overlong, real-ip ignored":   {map[string][]string{"X-Forwarded-For": {strings.Repeat("1", 5000)}, "X-Real-IP": {"198.51.100.2"}}, "127.0.0.1"},
		"only trusted, nearest entry": {map[string][]string{"X-Forwarded-For": {"10.0.0.1, 10.0.0.2"}, "X-Real-IP": {"198.51.100.2"}}, "10.0.0.2"},
		"malformed before untrusted":  {map[string][]string{"X-Forwarded-For": {"198.51.100.9, garbage, 10.0.0.1"}}, "127.0.0.1"},
		"nothing usable, peer used":   {map[string][]string{}, "127.0.0.1"},
		"malformed real-ip, peer":     {map[string][]string{"X-Forwarded-For": {" , "}, "X-Real-IP": {"bogus"}}, "127.0.0.1"},
		"empty real-ip, peer":         {map[string][]string{"X-Real-IP": {""}}, "127.0.0.1"},
		"entries with spaces trimmed": {map[string][]string{"X-Forwarded-For": {"  198.51.100.7  "}}, "198.51.100.7"},
		"overlong header ignored":     {map[string][]string{"X-Forwarded-For": {strings.Repeat("1", 5000)}}, "127.0.0.1"},
	} {
		t.Run(name, func(t *testing.T) {
			got := r.ClientIP(request("127.0.0.1:50000", tc.headers))
			if got != tc.want {
				t.Errorf("Expected %q, got %q", tc.want, got)
			}
		})
	}
}

func TestPeerWithoutPortOrEmpty(t *testing.T) {
	r := resolver(t)
	if got := r.ClientIP(request("203.0.113.9", nil)); got != "203.0.113.9" {
		t.Errorf("Expected 203.0.113.9, got %q", got)
	}
	if got := r.ClientIP(request("", nil)); got != "" {
		t.Errorf("Expected empty client IP for empty peer, got %q", got)
	}
}

func TestMalformedTrustedProxiesAreRejected(t *testing.T) {
	for _, entry := range []string{"", "localhost", "10.0.0.0/33", "1.2.3", "10.0.0.1/8x"} {
		_, err := NewResolver([]string{"127.0.0.1", entry})
		if err == nil {
			t.Errorf("Expected an error for TRUSTED_PROXIES entry %q", entry)
			continue
		}
		if !strings.Contains(err.Error(), "TRUSTED_PROXIES") || !strings.Contains(err.Error(), entry) {
			t.Errorf("Expected error naming TRUSTED_PROXIES and %q, got %q", entry, err)
		}
	}
}

func TestDefaultResolverIgnoresHeadersUntilConfigured(t *testing.T) {
	got := ClientIP(request("127.0.0.1:50000", map[string][]string{"X-Forwarded-For": {"198.51.100.7"}}))
	if got != "127.0.0.1" {
		t.Errorf("Expected peer 127.0.0.1 before configuration, got %q", got)
	}
	restore := SetTrustedProxiesForTest("127.0.0.1")
	got = ClientIP(request("127.0.0.1:50000", map[string][]string{"X-Forwarded-For": {"198.51.100.7"}}))
	restore()
	if got != "198.51.100.7" {
		t.Errorf("Expected 198.51.100.7 once configured, got %q", got)
	}
}
