package shamir

import "math/big"

// Combine uses lagrange interpolation at x=0
func Combine(shares []Share) *big.Int {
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
	return secret
}
