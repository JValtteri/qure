package config

import (
    "testing"
    "log"
    "io"
    "os"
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
