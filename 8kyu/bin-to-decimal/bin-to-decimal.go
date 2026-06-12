// Package bintodecimal resolve o kata "Bin To Decimal" do Codewars (8kyu)
// https://www.codewars.com/kata/57a5c31ce298a7e6b7000334
package bintodecimal

func BinToDecimal(bin string) int {
	result := 0
	for _, bit := range bin {
		result = result*2 + int(bit-'0')
	}
	return result
}
