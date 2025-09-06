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
	got, err := Combine(shares[:3])
	if err != nil {
		t.Fatal(err)
	}
	if got.Cmp(secret) != 0 {
		t.Errorf("got %v want %v", got, secret)
	}
}

func TestCombineDuplicate(t *testing.T) {
	shares, _ := Split(big.NewInt(5), 2, 3)
	_, err := Combine([]Share{shares[0], shares[0]})
	if err == nil {
		t.Error("expected error")
	}
}
