package crypt

import (
    "errors"
    "log"
    "runtime"
    "sync"
    "sync/atomic"
    "time"
	c "github.com/JValtteri/qure/server/internal/config"
    "github.com/alexedwards/argon2id"
)


type Hash string

// ErrBusy is returned when an Argon2id operation could not get a free slot
// within the queue timeout. The caller should report a retryable "busy" error.
var ErrBusy = errors.New("server busy: too many password operations")

// parms holds the settings used for new hashes. It starts with the defaults
// from config and is replaced by InitHashParameters after config is loaded.
var parms = hashParametersFrom(c.GetConfig())

// InitHashParameters builds hash settings and the Argon2id concurrency cap from
// the loaded startup config. It must run before the server starts creating
// hashes; saved hashes keep the parameters encoded in them and do not need to
// be rewritten.
func InitHashParameters() {
	parms = hashParametersFrom(c.GetConfig())
	slots.Store(hashSlotsFrom(c.GetConfig()))
	dummy = &dummyHash{}
	CompareToDummyHash(Key(""))	// Build the dummy hash now, not on the first login
}

// hashSlots caps how many Argon2id operations run at once. Each operation
// holds one token of the buffered channel; a caller that cannot get one within
// wait fails with ErrBusy instead of queueing without bound.
type hashSlots struct {
	tokens chan struct{}
	wait   time.Duration
}

var slots atomic.Pointer[hashSlots]

func init() {
	slots.Store(hashSlotsFrom(c.GetConfig()))
}

func newHashSlots(limit int, wait time.Duration) *hashSlots {
	if limit < 1 {
		limit = 1
	}
	return &hashSlots{tokens: make(chan struct{}, limit), wait: wait}
}

func hashSlotsFrom(cfg c.Config) *hashSlots {
	limit := cfg.HASH_MAX_CONCURRENT
	if limit == 0 {
		limit = runtime.GOMAXPROCS(0)
	}
	return newHashSlots(limit, time.Duration(cfg.HASH_QUEUE_TIMEOUT_MS)*time.Millisecond)
}

// SetHashConcurrencyForTest is a test-only hook: it replaces the Argon2id
// concurrency cap until the returned restore function runs.
func SetHashConcurrencyForTest(limit int, wait time.Duration) func() {
	previous := slots.Swap(newHashSlots(limit, wait))
	return func() { slots.Store(previous) }
}

// withHashSlot runs one Argon2id operation in a free slot, or returns ErrBusy
// if none frees up in time.
func withHashSlot(operation func()) error {
	s := slots.Load()
	select {
	case s.tokens <- struct{}{}:
	default:
		timer := time.NewTimer(s.wait)
		defer timer.Stop()
		select {
		case s.tokens <- struct{}{}:
		case <-timer.C:
			return ErrBusy
		}
	}
	defer func() { <-s.tokens }()
	operation()
	if observe := operationObserver.Load(); observe != nil {
		(*observe)()
	}
	return nil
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
// hash. It never matches. It returns ErrBusy like any other comparison.
func CompareToDummyHash(key Key) error {
	d := dummy
	d.once.Do(func() {
		secret, err := randomChars(32)
		if err != nil {
			log.Printf("Error generating dummy hash secret: %v\n", err)
		}
		// Built outside the concurrency cap: it runs once, at startup.
		d.hash = createHash("dummy:" + secret)
	})
	_, err := CompareToHash(key, d.hash)
	return err
}

// operationObserver is a test-only hook called inside the slot after every
// Argon2id operation.
var operationObserver atomic.Pointer[func()]

// ObserveHashOperationsForTest is a test-only hook: observe is called after
// every Argon2id operation (hash or comparison), while that operation still
// holds its concurrency slot, until the returned restore function runs.
func ObserveHashOperationsForTest(observe func()) func() {
	previous := operationObserver.Swap(&observe)
	return func() { operationObserver.Store(previous) }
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

// GenerateHash hashes a password with Argon2id. It returns ErrBusy if no
// Argon2id slot frees up in time.
func GenerateHash [ K Key | string ](password K) (Hash, error) {
    var hash Hash
    err := withHashSlot(func() { hash = createHash(string(password)) })
    return hash, err
}

func createHash(password string) Hash {
    hash, err := argon2id.CreateHash(password, parms)
    if err != nil {
        log.Printf("Error in hash generation: %v\n", err)
    }
    return Hash(hash)
}

// CompareToHash compares a password to an Argon2id hash. It returns ErrBusy
// (and no match) if no Argon2id slot frees up in time.
func CompareToHash [ K Key | string ](key K, hash Hash) (bool, error) {
    var match bool
    err := withHashSlot(func() {
        var compareErr error
        match, compareErr = argon2id.ComparePasswordAndHash(string(key), string(hash))
        if compareErr != nil {
            log.Printf("Error in hash comparison: %v\n", compareErr)
        }
    })
    return match, err
}
