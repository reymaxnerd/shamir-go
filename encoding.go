package shamir

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// EncodeShare turns a share into a string like "1-ff"
func EncodeShare(s Share) string {
	return fmt.Sprintf("%x-%x", s.X, s.Y)
}

func DecodeShare(str string) (Share, error) {
	parts := strings.Split(strings.TrimSpace(str), "-")
	if len(parts) != 2 {
		return Share{}, errors.New("bad share")
	}
	x, ok := new(big.Int).SetString(parts[0], 16)
	if !ok {
		return Share{}, errors.New("bad share")
	}
	y, ok := new(big.Int).SetString(parts[1], 16)
	if !ok {
		return Share{}, errors.New("bad share")
	}
	return Share{X: x, Y: y}, nil
}
