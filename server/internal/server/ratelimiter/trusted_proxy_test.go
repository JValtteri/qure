package ratelimiter

import (
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JValtteri/qure/server/internal/clientip"
)

const proxyAddr = "127.0.0.1:41000"

func newTestLimiter(maxTokens float64) *IPLimiter {
	return &IPLimiter{
		bucketConfig:  bucketConfig{maxTokens: maxTokens, tokensPerMinute: 0},
		buckets:       make(map[IP]*LimitRule),
		lastResetTime: time.Now(),
	}
}

func viaProxy(handler http.HandlerFunc, client string) int {
	request := httptest.NewRequest(http.MethodPost, "/api/user/login", nil)
	request.RemoteAddr = proxyAddr
	request.Header.Set("X-Forwarded-For", client)
	response := httptest.NewRecorder()
	handler(response, request)
	return response.Code
}

func okHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func TestClientsBehindTrustedProxyGetSeparateBuckets(t *testing.T) {
	t.Cleanup(clientip.SetTrustedProxiesForTest("127.0.0.1"))
	handler := RateLimiter(newTestLimiter(2), okHandler)

	for range 2 {
		if code := viaProxy(handler, "198.51.100.1"); code != http.StatusOK {
			t.Fatalf("Expected first client's burst to pass, got %d", code)
		}
	}
	if code := viaProxy(handler, "198.51.100.1"); code != http.StatusTooManyRequests {
		t.Fatalf("Expected first client to be limited, got %d", code)
	}
	if code := viaProxy(handler, "198.51.100.2"); code != http.StatusOK {
		t.Errorf("Expected second client behind the same proxy to have its own bucket, got %d", code)
	}
}

func TestUntrustedProxyHeadersShareThePeerBucket(t *testing.T) {
	handler := RateLimiter(newTestLimiter(1), okHandler)

	if code := viaProxy(handler, "198.51.100.1"); code != http.StatusOK {
		t.Fatalf("Expected first request to pass, got %d", code)
	}
	if code := viaProxy(handler, "198.51.100.2"); code != http.StatusTooManyRequests {
		t.Errorf("Expected a spoofed X-Forwarded-For from an untrusted peer to be ignored, got %d", code)
	}
}

func TestRateLimitAlertNamesResolvedClientIP(t *testing.T) {
	t.Cleanup(clientip.SetTrustedProxiesForTest("127.0.0.1"))
	limiter := newTestLimiter(0)
	handler := RateLimiter(limiter, okHandler)
	for range 5 {
		viaProxy(handler, "198.51.100.7")
	}

	logs := &capturedLogs{newLine: make(chan string, 8)}
	previousOutput := log.Writer()
	log.SetOutput(logs)
	t.Cleanup(func() { log.SetOutput(previousOutput) })
	go ipLimiterWatchdog(limiter, 1.0/600.0, 0) // 100ms reset interval

	timeout := time.After(3 * time.Second)
	for {
		select {
		case line := <-logs.newLine:
			if !strings.Contains(line, "RATE LIMITER") {
				continue
			}
			if !strings.Contains(line, "198.51.100.7") || strings.Contains(line, "127.0.0.1") {
				t.Fatalf("Expected the alert to name the client 198.51.100.7, not the proxy; got %q", line)
			}
			return
		case <-timeout:
			t.Fatal("Watchdog did not report the blocked client")
		}
	}
}
