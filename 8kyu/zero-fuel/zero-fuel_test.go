package zerofuel

import "testing"

func TestZeroFuel(t *testing.T) {
	doTest := func(distanceToPump int, mpg int, fuelLeft int, expected bool) {
		got := ZeroFuel(distanceToPump, mpg, fuelLeft)
		if got != expected {
			t.Errorf(
				"ZeroFuel(%d, %d, %d) = %v, want %v",
				distanceToPump, mpg, fuelLeft, got, expected,
			)
		}
	}

	doTest(50, 25, 2, true)
	doTest(60, 30, 3, true)
	doTest(70, 25, 1, false)
	doTest(100, 25, 3, false)
	doTest(51, 25, 2, false)
}
