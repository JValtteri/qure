package crypt

import (
    "log"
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
    return match
}
