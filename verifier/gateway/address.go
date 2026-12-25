//go:build linux

package gateway

import (
	"encoding/binary"
	"math/bits"
	"strings"
)

// checksum gives an address the capital letters of EIP-55. After a typing error
// other letters have to be capital, so that the error shows.
func checksum(address string) string {
	out := []byte(strings.ToLower(address))
	digits := out[len("0x"):]
	hash := keccak256(digits)
	for i, c := range digits {
		if half := hash[i/2] >> (4 - i%2*4) & 15; half > 7 && c > '9' {
			digits[i] = c - 'a' + 'A'
		}
	}
	return string(out)
}

// keccak256 is the hash of Ethereum for less than 136 bytes. SHA3-256 of the
// standard library is the same except for the padding.
func keccak256(data []byte) (digest [32]byte) {
	var block [136]byte
	block[copy(block[:], data)] = 1
	block[135] |= 0x80
	var a [25]uint64
	for i := range len(block) / 8 {
		a[i] = binary.LittleEndian.Uint64(block[8*i:])
	}
	for _, constant := range rounds {
		var c [5]uint64
		for i, lane := range a {
			c[i%5] ^= lane
		}
		for i := range a {
			a[i] ^= c[(i+4)%5] ^ bits.RotateLeft64(c[(i+1)%5], 1)
		}
		x, y, moved := 1, 0, a[1]
		for i := range 24 {
			x, y = y, (2*x+3*y)%5
			a[x+5*y], moved = bits.RotateLeft64(moved, (i+1)*(i+2)/2%64), a[x+5*y]
		}
		for y := 0; y < 25; y += 5 {
			row := [5]uint64(a[y : y+5])
			for x := range row {
				a[y+x] = row[x] ^ row[(x+2)%5]&^row[(x+1)%5]
			}
		}
		a[0] ^= constant
	}
	for i := range 4 {
		binary.LittleEndian.PutUint64(digest[8*i:], a[i])
	}
	return digest
}

var rounds = [24]uint64{
	0x0000000000000001, 0x0000000000008082, 0x800000000000808a, 0x8000000080008000, 0x000000000000808b, 0x0000000080000001,
	0x8000000080008081, 0x8000000000008009, 0x000000000000008a, 0x0000000000000088, 0x0000000080008009, 0x000000008000000a,
	0x000000008000808b, 0x800000000000008b, 0x8000000000008089, 0x8000000000008003, 0x8000000000008002, 0x8000000000000080,
	0x000000000000800a, 0x800000008000000a, 0x8000000080008081, 0x8000000000008080, 0x0000000080000001, 0x8000000080008008,
}
