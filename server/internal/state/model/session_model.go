package model

import (
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)


type Session struct {
	Key			crypt.Key		// Session cookie
	ExpiresDt	utils.Epoch
	Fingerprint	crypt.FingerprintHash
	IssuedNano	int64			// When the session was created, in Unix nanoseconds. Zero for sessions saved before it was recorded
}
