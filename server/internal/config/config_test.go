package config

import (
    "testing"
    "log"
    "io"
    "net/http"
    "net/http/httptest"
    "os"
    "path/filepath"
    "strings"

    "github.com/JValtteri/qure/server/internal/clientip"
)

func TestNull1(t *testing.T) {
    log.SetOutput(io.Discard)
    log.SetOutput(os.Stdout)
    if false {
        t.Errorf("Error\n")
    }
}

func TestTLSConfig(t *testing.T) {
    expect_url  := "localhost"
    expect_port := "5522"
    expect_tls  := true
    expect_cer  := "cert.pem"
    expect_pem  := "privkey.pem"
    log.SetOutput(io.Discard)
    LoadConfig("test_tls_config.json")
    log.SetOutput(os.Stdout)
    cfg := GetConfig()
    if cfg.ORIGIN_URL != expect_url {
        t.Errorf("Expected: %v, Got: %v\n", expect_url, cfg.ORIGIN_URL)
    }
    if cfg.SERVER_PORT != expect_port {
        t.Errorf("Expected: %v, Got: %v\n", expect_port, cfg.SERVER_PORT)
    }
    if cfg.ENABLE_TLS != expect_tls {
        t.Errorf("Expected: %v, Got: %v\n", expect_tls, cfg.ENABLE_TLS)
    }
    if cfg.CERT_FILE != expect_cer {
        t.Errorf("Expected: %v, Got: %v\n", expect_tls, cfg.ENABLE_TLS)
    }
    if cfg.PRIVATE_KEY_FILE != expect_pem {
        t.Errorf("Expected: %v, Got: %v\n", expect_tls, cfg.ENABLE_TLS)
    }
}

func TestLoadConfig(t *testing.T) {
    expect_url  := "localhost"
    expect_port := "5522"
    expect_tls  := false
    LoadConfig("../../config.json.example")
    log.SetOutput(os.Stdout)
    cfg := GetConfig()
    if cfg.ORIGIN_URL != expect_url {
        t.Errorf("Expected: %v, Got: %v\n", expect_url, cfg.ORIGIN_URL)
    }
    if cfg.SERVER_PORT != expect_port {
        t.Errorf("Expected: %v, Got: %v\n", expect_port, cfg.SERVER_PORT)
    }
    if cfg.ENABLE_TLS != expect_tls {
        t.Errorf("Expected: %v, Got: %v\n", expect_tls, cfg.ENABLE_TLS)
    }
}

func TestConfigCannotBeChangedAfterLoad(t *testing.T) {
    LoadConfig("../../config.json.example")
    loaded := GetConfig()
    expectPort := loaded.SERVER_PORT
    expectHashMemory := loaded.HASH_MEMORY

    loaded.SERVER_PORT = "9999"
    loaded.HASH_MEMORY = 1

    current := GetConfig()
    if current.SERVER_PORT != expectPort {
        t.Errorf("Expected: %v, Got: %v\n", expectPort, current.SERVER_PORT)
    }
    if current.HASH_MEMORY != expectHashMemory {
        t.Errorf("Expected: %v, Got: %v\n", expectHashMemory, current.HASH_MEMORY)
    }
}

func TestSessionCookieIsSecureByDefault(t *testing.T) {
    original := loadedConfig
    t.Cleanup(func() { loadedConfig = original })
    dir := t.TempDir()
    write := func(name, body string) string {
        path := filepath.Join(dir, name)
        if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
            t.Fatalf("write config: %v", err)
        }
        return path
    }

    LoadConfig(write("empty.json", `{}`))
    if GetConfig().INSECURE_SESSION_COOKIE {
        t.Errorf("INSECURE_SESSION_COOKIE defaults to true, want false")
    }
    LoadConfig(write("insecure.json", `{"INSECURE_SESSION_COOKIE": true}`))
    if !GetConfig().INSECURE_SESSION_COOKIE {
        t.Errorf("INSECURE_SESSION_COOKIE: true was not loaded")
    }
}

func TestLoginThrottleAndTrustedDeviceDefaults(t *testing.T) {
    cfg := GetConfig()
    if cfg.LOGIN_THROTTLE_MAX_SECONDS != 300 {
        t.Errorf("LOGIN_THROTTLE_MAX_SECONDS = %d, want 300", cfg.LOGIN_THROTTLE_MAX_SECONDS)
    }
    if cfg.TRUSTED_DEVICE_DAYS != 90 {
        t.Errorf("TRUSTED_DEVICE_DAYS = %d, want 90", cfg.TRUSTED_DEVICE_DAYS)
    }
    if cfg.TRUSTED_DEVICE_MAX_FAILURES != 3 {
        t.Errorf("TRUSTED_DEVICE_MAX_FAILURES = %d, want 3", cfg.TRUSTED_DEVICE_MAX_FAILURES)
    }
}

func writeConfig(t *testing.T, body string) string {
    t.Helper()
    path := filepath.Join(t.TempDir(), "config.json")
    if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
        t.Fatalf("write config: %v", err)
    }
    return path
}

func TestTrustedProxiesEmptyByDefault(t *testing.T) {
    original := loadedConfig
    t.Cleanup(func() { loadedConfig = original })
    if err := loadConfig(writeConfig(t, `{}`)); err != nil {
        t.Fatalf("loadConfig: %v", err)
    }
    if got := GetConfig().TRUSTED_PROXIES; len(got) != 0 {
        t.Errorf("TRUSTED_PROXIES defaults to %q, want empty", got)
    }
}

func TestTrustedProxiesLoaded(t *testing.T) {
    original := loadedConfig
    t.Cleanup(func() { loadedConfig = original })
    if err := loadConfig(writeConfig(t, `{"TRUSTED_PROXIES": ["127.0.0.1", "172.17.0.0/16", "::1"]}`)); err != nil {
        t.Fatalf("loadConfig: %v", err)
    }
    got := GetConfig().TRUSTED_PROXIES
    if len(got) != 3 || got[0] != "127.0.0.1" || got[1] != "172.17.0.0/16" || got[2] != "::1" {
        t.Fatalf("TRUSTED_PROXIES = %q", got)
    }
    got[0] = "0.0.0.0/0"
    if GetConfig().TRUSTED_PROXIES[0] != "127.0.0.1" {
        t.Errorf("Changing the returned TRUSTED_PROXIES changed the loaded config")
    }
}

func TestMalformedTrustedProxiesFailValidation(t *testing.T) {
    original := loadedConfig
    t.Cleanup(func() { loadedConfig = original })
    err := loadConfig(writeConfig(t, `{"TRUSTED_PROXIES": ["127.0.0.1", "my-proxy.local"]}`))
    if err == nil {
        t.Fatalf("Expected a validation error for a malformed TRUSTED_PROXIES entry")
    }
    if !strings.Contains(err.Error(), "TRUSTED_PROXIES") || !strings.Contains(err.Error(), "my-proxy.local") {
        t.Errorf("Expected an error naming TRUSTED_PROXIES and the bad entry, got %q", err)
    }
}

// Loading the config is the one place TRUSTED_PROXIES is parsed: it also
// configures client IP resolution, and a malformed list keeps the previous
// proxies as well as the previous config.
func TestLoadingConfigConfiguresTrustedProxies(t *testing.T) {
    original := loadedConfig
    t.Cleanup(clientip.SetTrustedProxiesForTest())
    t.Cleanup(func() { loadedConfig = original })
    proxied := httptest.NewRequest(http.MethodGet, "/", nil)
    proxied.RemoteAddr = "127.0.0.1:40000"
    proxied.Header.Set("X-Forwarded-For", "198.51.100.7")

    if err := loadConfig(writeConfig(t, `{"TRUSTED_PROXIES": ["127.0.0.1"]}`)); err != nil {
        t.Fatalf("loadConfig: %v", err)
    }
    if got := clientip.ClientIP(proxied); got != "198.51.100.7" {
        t.Errorf("client IP behind the configured proxy = %q, want 198.51.100.7", got)
    }
    if err := loadConfig(writeConfig(t, `{"TRUSTED_PROXIES": ["bad-entry"]}`)); err == nil {
        t.Fatalf("Expected a validation error")
    }
    if got := clientip.ClientIP(proxied); got != "198.51.100.7" {
        t.Errorf("after a rejected config, client IP = %q, want the previous proxies kept", got)
    }
    if got := GetConfig().TRUSTED_PROXIES; len(got) != 1 || got[0] != "127.0.0.1" {
        t.Errorf("after a rejected config, TRUSTED_PROXIES = %q, want the previous list kept", got)
    }
}

func TestCleanupIntervalDefaultsToTenMinutes(t *testing.T) {
    if got := GetConfig().CLEANUP_INTERVAL_MINUTES; got != 10 {
        t.Errorf("CLEANUP_INTERVAL_MINUTES = %d, want 10", got)
    }
}

func TestCleanupIntervalBelowOneMinuteIsRaised(t *testing.T) {
    original := GetConfig()
    t.Cleanup(func() { loadedConfig = original })
    if err := loadConfig(writeConfig(t, `{"CLEANUP_INTERVAL_MINUTES": 0}`)); err != nil {
        t.Fatalf("loadConfig: %v", err)
    }
    if got := GetConfig().CLEANUP_INTERVAL_MINUTES; got != 1 {
        t.Errorf("CLEANUP_INTERVAL_MINUTES = %d, want 1", got)
    }
}
