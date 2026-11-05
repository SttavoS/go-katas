package bintodecimal

import "testing"

func TestBinToDecimal(t *testing.T) {
	type binToDecimal struct {
		bin    string
		expect int
	}

	table := []binToDecimal{
		{"0", 0},
		{"1", 1},
		{"10", 2},
		{"11", 3},
		{"101010", 42},
		{"1001001", 73},
	}

	for _, item := range table {
		result := BinToDecimal(item.bin)

		if result != item.expect {
			t.Errorf("Expected %v but got %v", item.expect, result)
		}
	}
}
