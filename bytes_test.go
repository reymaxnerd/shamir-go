package shamir

import "testing"

func TestBytes(t *testing.T) {
	shares, err := SplitBytes([]byte("hello world"), 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	got, err := CombineBytes(shares[:2])
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello world" {
		t.Errorf("got %q", got)
	}
}
