package shamir

import (
	"errors"
	"math/big"
)

var ErrTooLong = errors.New("secret too long")

// TODO leading zero bytes get lost, should fix this
func SplitBytes(secret []byte, threshold, n int) ([]Share, error) {
	if len(secret) > 64 {
		return nil, ErrTooLong
	}
	return Split(new(big.Int).SetBytes(secret), threshold, n)
}

func CombineBytes(shares []Share) ([]byte, error) {
	v, err := Combine(shares)
	if err != nil {
		return nil, err
	}
	return v.Bytes(), nil
}
