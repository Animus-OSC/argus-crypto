// Package malleability is a synthetic ledger that names a payment by the hash
// of its signature, so that a second valid signature pays twice.
package malleability

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"errors"
	"math/big"
)

type Payment struct {
	Message []byte
	R, S    *big.Int
}

type Ledger struct {
	Owner *ecdsa.PublicKey
	// LowS refuses the larger of the two valid values of S.
	LowS bool
	Paid int
	seen map[[32]byte]bool
}

func (l *Ledger) Pay(p Payment) error {
	n := elliptic.P256().Params().N
	if l.LowS && p.S.Cmp(new(big.Int).Rsh(n, 1)) > 0 {
		return errors.New("S is not in its lower half")
	}
	digest := sha256.Sum256(p.Message)
	if !ecdsa.Verify(l.Owner, digest[:], p.R, p.S) {
		return errors.New("invalid signature")
	}
	id := sha256.Sum256(append(p.R.FillBytes(make([]byte, 32)), p.S.FillBytes(make([]byte, 32))...))
	if l.seen[id] {
		return errors.New("already paid")
	}
	if l.seen == nil {
		l.seen = map[[32]byte]bool{}
	}
	l.seen[id] = true
	l.Paid++
	return nil
}
