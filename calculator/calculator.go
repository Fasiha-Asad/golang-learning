// Package name for our calculator folder
package calculator

import "fmt"

// Starts with a CAPITAL letter ('A' in Add) = PUBLIC, so 'main' can call calculator.Add().
// Takes two numbers (a and b) and prints their sum on the same line.
// (If written as 'add' with a small 'a', it would be PRIVATE to this package only.)
func Add(a int, b int) {
	fmt.Print("Addition:", a+b)
}

// Starts with a CAPITAL letter ('S' in Square) = PUBLIC, so 'main' can call calculator.Square().
// Takes one number, multiplies it by itself, and sends (returns) the answer back.
func Square(number int) int {
	return number * number
}