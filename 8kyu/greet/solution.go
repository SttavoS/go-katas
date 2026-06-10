// Package greet resolve o kata "Returning Strings" do Codewars (8kyu)
// https://www.codewars.com/kata/55a70521798b14d4750000a4
package greet

import "fmt"

func Greet(name string) string {
	return fmt.Sprintf("Hello, %s how are you doing today?", name)
}
