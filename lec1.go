// Defines the executable package; Go requires lowercase 'package' and 'main' as the entry point
package main

// Import standard library packages for I/O, math, string manipulation, and time
import (
	"fmt"
	"math"
	"strings"
	"time"
	"golang/src"
	"golang/calculator"
)

// Entry point where program execution starts
func main() {
	// Print lines of text to standard output
	fmt.Println("I am learning go")
	fmt.Println("This is my first language journey")

	// Calculate the square root of 25 (returns float64) using short variable declaration (:=)
	result := math.Sqrt(25)

	// Convert the string to all uppercase letters
	Upper := strings.ToUpper("hello fasiha")

	// Print labeled outputs alongside variable values
	fmt.Println("Square:", result)
	fmt.Println("InUpper:", Upper)

	// Check if "love" exists inside "I love Go" and print the boolean result (true)
	fmt.Println(strings.Contains("I love Go", "love"))

	// Fetch and print the current local date and time
	fmt.Println(time.Now())

	src.Something()

	calculator.Add(5,6)

	answer:=calculator.Square(6)
	fmt.Println("Square:",answer)
}