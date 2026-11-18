package greader

import "github.com/felix/weir/internal/secrethash"

// Re-export hashing helpers for greader package callers.
var (
	HashSecret      = secrethash.Hash
	VerifySecret    = secrethash.Verify
	RandomSecret    = secrethash.Random
	Prefix          = secrethash.Prefix
	RandomEditToken = secrethash.RandomEditToken
)
