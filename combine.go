package shamir

import (
	"errors"
	"math/big"
)

var ErrDuplicateShare = errors.New("duplicate share")

// Combine uses lagrange interpolation at x=0
func Combine(shares []Share) (*big.Int, error) {
	// ModInverse returns nil if two shares have the same x
	seen := map[string]bool{}
	for _, s := range shares {
		k := s.X.String()
		if seen[k] {
			return nil, ErrDuplicateShare
		}
		seen[k] = true
	}

	secret := new(big.Int)
	for i, si := range shares {
		num := big.NewInt(1)
		den := big.NewInt(1)
		for j, sj := range shares {
			if i == j {
				continue
			}
			num.Mul(num, new(big.Int).Neg(sj.X))
			num.Mod(num, Prime)
			den.Mul(den, new(big.Int).Sub(si.X, sj.X))
			den.Mod(den, Prime)
		}
		term := new(big.Int).Mul(si.Y, num)
		term.Mul(term, new(big.Int).ModInverse(den, Prime))
		secret.Add(secret, term)
		secret.Mod(secret, Prime)
	}
	return secret, nil
}
