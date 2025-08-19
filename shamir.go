package shamir

import (
	"errors"
	"math/big"
)

var ErrBadThreshold = errors.New("threshold must be between 2 and n")

type Share struct {
	X *big.Int
	Y *big.Int
}

// Split makes n shares, you need threshold of them to get the secret back
func Split(secret *big.Int, threshold, n int) ([]Share, error) {
	if threshold < 2 || threshold > n {
		return nil, ErrBadThreshold
	}

	poly, err := newPolynomial(secret, threshold-1)
	if err != nil {
		return nil, err
	}

	shares := make([]Share, n)
	for i := 0; i < n; i++ {
		x := big.NewInt(int64(i + 1))
		shares[i] = Share{X: x, Y: poly.eval(x)}
	}
	return shares, nil
}
