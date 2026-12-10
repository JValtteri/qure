package crypt

import (
    "log"
    "sync"
    "sync/atomic"
	c "github.com/JValtteri/qure/server/internal/config"
    "github.com/alexedwards/argon2id"
)


type Hash string

// parms holds the settings used for new hashes. It starts with the defaults
// from config and is replaced by InitHashParameters after config is loaded.
var parms = hashParametersFrom(c.GetConfig())

// InitHashParameters builds hash settings from the loaded startup config.
// It must run before the server starts creating hashes; saved hashes keep the
// parameters encoded in them and do not need to be rewritten.
func InitHashParameters() {
	parms = hashParametersFrom(c.GetConfig())
	dummy = &dummyHash{}
	CompareToDummyHash(Key(""))	// Build the dummy hash now, not on the first login
}

// dummyHash is a hash of a random secret made with the current parameters.
// CompareToDummyHash compares against it so that a login for an unknown email
// does the same Argon2id work as a login for a known one.
type dummyHash struct {
	once sync.Once
	hash Hash
}

var dummy = &dummyHash{}

// CompareToDummyHash runs one full Argon2id comparison against a fixed dummy
// hash. It never matches.
func CompareToDummyHash(key Key) {
	d := dummy
	d.once.Do(func() {
		secret, err := randomChars(32)
		if err != nil {
			log.Printf("Error generating dummy hash secret: %v\n", err)
		}
		d.hash = GenerateHash("dummy:" + secret)
	})
	CompareToHash(key, d.hash)
}

// comparisonObserver is a test-only hook called after every hash comparison.
var comparisonObserver atomic.Pointer[func()]

// ObserveHashComparisonsForTest is a test-only hook: observe is called after
// every Argon2id comparison until the returned restore function runs.
func ObserveHashComparisonsForTest(observe func()) func() {
	previous := comparisonObserver.Swap(&observe)
	return func() { comparisonObserver.Store(previous) }
}

func hashParametersFrom(cfg c.Config) *argon2id.Params {
	return &argon2id.Params{
		Memory: cfg.HASH_MEMORY,
		Iterations: cfg.HASH_ITERATIONS,
		Parallelism: cfg.HASH_PARALLELISM,
		SaltLength: 16,
		KeyLength: 32,
	}
}

func GenerateHash [ K Key | string ](password K) Hash {
    key := string(password)
    hash, err := argon2id.CreateHash(key, parms)
    if err != nil {
        log.Printf("Error in hash generation: %v\n", err)
    }
    return Hash(hash)
}

func CompareToHash [ K Key | string ](key K, hash Hash) bool {
    match, err := argon2id.ComparePasswordAndHash(string(key), string(hash))
    if err != nil {
        log.Printf("Error in hash comparison: %v\n", err)
    }
    if observe := comparisonObserver.Load(); observe != nil {
        (*observe)()
    }
    return match
}
