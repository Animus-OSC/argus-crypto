package malleability

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"math/big"
	"testing"
)

// twice signs once and returns the signature and its mirror image, which
// anyone can compute without the key.
func twice(t *testing.T) (*ecdsa.PublicKey, Payment, Payment) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	message := []byte("pay 1 to B")
	digest := sha256.Sum256(message)
	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	n := elliptic.P256().Params().N
	return &key.PublicKey, Payment{message, r, s}, Payment{message, r, new(big.Int).Sub(n, s)}
}

func TestOneSignaturePaysTwice(t *testing.T) {
	owner, first, second := twice(t)
	l := Ledger{Owner: owner}
	if err := l.Pay(first); err != nil {
		t.Fatal(err)
	}
	if err := l.Pay(first); err == nil {
		t.Fatal("a plain replay was paid")
	}
	if err := l.Pay(second); err != nil || l.Paid != 2 {
		t.Fatalf("the mirrored signature was refused: %v", err)
	}
}

func TestLowSPaysOnce(t *testing.T) {
	owner, first, second := twice(t)
	l := Ledger{Owner: owner, LowS: true}
	_, _ = l.Pay(first), l.Pay(second)
	if l.Paid != 1 {
		t.Fatalf("paid %d times", l.Paid)
	}
}
