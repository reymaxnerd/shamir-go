package shamir

import "math/big"

type polynomial []*big.Int

// coefficients, p[0] is the secret
func newPolynomial(secret *big.Int, degree int) (polynomial, error) {
	p := make(polynomial, degree+1)
	p[0] = new(big.Int).Set(secret)
	for i := 1; i <= degree; i++ {
		c, err := randInt()
		if err != nil {
			return nil, err
		}
		p[i] = c
	}
	return p, nil
}

func (p polynomial) eval(x *big.Int) *big.Int {
	result := new(big.Int)
	for i := len(p) - 1; i >= 0; i-- {
		result.Mul(result, x)
		result.Add(result, p[i])
		result.Mod(result, Prime)
	}
	return result
}
