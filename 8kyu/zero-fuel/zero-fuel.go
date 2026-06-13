// Package zerofuel resolve o kata "Will you make it?" do Codewars (8kyu)
// https://www.codewars.com/kata/5861d28f124b35723e00005e
package zerofuel

func ZeroFuel(distanceToPump int, mpg int, fuelLeft int) bool {
	return float64(distanceToPump)/float64(mpg) <= float64(fuelLeft)
}
