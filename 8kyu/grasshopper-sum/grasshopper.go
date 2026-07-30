// Package grasshoppersum resolve o kata "Grasshopper - Summation" do Codewars (8kyu)
// https://www.codewars.com/kata/55d24f55d7dd296eb9000030
package grasshoppersum

func Grasshopper(n int) int {
	result := 0

	for i := 1; i <= n; i++ {
		result = result + i
	}

	return result
}
