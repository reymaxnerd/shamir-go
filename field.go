package shamir

import (
	"crypto/rand"
	"math/big"
)

// 2^521 - 1
var Prime = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 521), big.NewInt(1))

func randInt() (*big.Int, error) {
	return rand.Int(rand.Reader, Prime)
}
