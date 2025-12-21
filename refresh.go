package shamir

import "math/big"

// Refresh adds a random polynomial with constant term 0 to every share.
// The secret stays the same but old shares dont work with the new ones.
// TODO tests
func Refresh(shares []Share, threshold int) ([]Share, error) {
	if threshold < 2 || threshold > len(shares) {
		return nil, ErrBadThreshold
	}
	zero, err := newPolynomial(big.NewInt(0), threshold-1)
	if err != nil {
		return nil, err
	}
	out := make([]Share, len(shares))
	for i, s := range shares {
		y := new(big.Int).Add(s.Y, zero.eval(s.X))
		y.Mod(y, Prime)
		out[i] = Share{X: s.X, Y: y}
	}
	return out, nil
}
