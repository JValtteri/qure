package config

import (
    "testing"
    "log"
    "io"
    "os"
    "path/filepath"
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
