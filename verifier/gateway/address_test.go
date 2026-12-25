//go:build linux

package gateway

import (
	"encoding/hex"
	"strings"
	"testing"
)

func TestAddresses(t *testing.T) {
	for data, want := range map[string]string{
		"":                       "c5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470",
		"abc":                    "4e03657aea45a94fc7d47ba826c8d667c0d1e6e33a64a036ec44f58fa12d6c45",
		strings.Repeat("a", 135): "34367dc248bbd832f4e3e69dfaac2f92638bd0bbd18f2912ba4ef454919cf446",
	} {
		if got := keccak256([]byte(data)); hex.EncodeToString(got[:]) != want {
			t.Errorf("Keccak-256 of %.5q… is %x", data, got)
		}
	}
	// The examples of EIP-55 and the contracts that the gateway names.
	for _, address := range []string{
		"0x52908400098527886E0F7030069857D2E4169EE7", "0x8617E340B3D01FA5F11F306F4090FD50E238070D",
		"0xde709f2102306220921060314715629080e2fb77", "0x27b1fdb04752bbc536007a920d24acb045561c26",
		"0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed", "0xfB6916095ca1df60bB79Ce92cE3Ea74c37c5d359",
		"0xdbF03B407c01E7cD3CBea99509d93f8DDDC8C6FB", "0xD1220A0cf47c7B9Be7A2E6BA89F429762e7b9aDb",
		networks[Testnet].asset, networks[Mainnet].asset, nobody,
	} {
		if got := checksum(strings.ToLower(address)); got != address {
			t.Errorf("%s became %s", address, got)
		}
	}
	// Any other digit, and the wrong case of one letter, has to show.
	const address = "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"
	for i := 2; i < len(address); i++ {
		for _, digit := range "0123456789abcdefABCDEF" {
			if changed := address[:i] + string(digit) + address[i+1:]; changed != address && checksum(changed) == changed {
				t.Errorf("accepted %s", changed)
			}
		}
	}
}
