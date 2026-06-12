package bintodecimal

import "testing"

func TestBinToDecimal(t *testing.T) {
	tests := map[string]int{
		"0":       0,
		"1":       1,
		"10":      2,
		"11":      3,
		"101010":  42,
		"1001001": 73,
	}

	for bin, dec := range tests {
		want := dec
		got := BinToDecimal(bin)

		if got != want {
			t.Errorf("got %d want %d", got, want)
		}
	}
}
