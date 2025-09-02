package shamir

import (
	"math/big"
	"testing"
)

func TestSplitCombine(t *testing.T) {
	secret := big.NewInt(12345)
	shares, err := Split(secret, 3, 5)
	if err != nil {
		t.Fatal(err)
	}
	got := Combine(shares[:3])
	if got.Cmp(secret) != 0 {
		t.Errorf("got %v want %v", got, secret)
	}
}
