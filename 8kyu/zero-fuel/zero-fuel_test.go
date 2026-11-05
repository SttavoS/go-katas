package zerofuel

import "testing"

func TestZeroFuel(t *testing.T) {
	type zeroFuel struct {
		distanceToPump, mpg, fuelLeft int
		expect                        bool
	}

	tests := []zeroFuel{
		{50, 25, 2, true},
		{60, 30, 3, true},
		{70, 25, 1, false},
		{100, 25, 3, false},
		{51, 25, 2, false},
	}

	for _, test := range tests {
		result := ZeroFuel(test.distanceToPump, test.mpg, test.fuelLeft)
		if result != test.expect {
			t.Errorf(
				"ZeroFuel(%d, %d, %d) = %v, want %v", test.distanceToPump, test.mpg, test.fuelLeft, result, test.expect,
			)
		}
	}
}
