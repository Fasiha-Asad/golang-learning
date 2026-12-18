
// Every runnable Go program starts with 'package main' 
package main

// Import built-in standard library packages and our own local custom packages
import (
	"fmt"
	"math"
	"strings"
	"time"
	"golang/src"        // Custom 'src' package
	"golang/calculator" // Custom 'calculator' package
	"golang/src/notification"
)

// init() runs automatically BEFORE main() for setup tasks.
// Imported packages are initialized before this package's init() function.
// main() runs after all package initialization is complete.
func init() {
	fmt.Println("Shop is ready")
}

// main() is the entry point where the program starts running.
func main() {

	// Print simple text lines to the screen
	fmt.Println("I am learning go")
	fmt.Println("This is my first language journey")

	// Calculate the square root of 25 (returns float64)
	result := math.Sqrt(25)

	// Convert the string to uppercase letters
	// 'upper' is a local variable inside the main() function.
	upper := strings.ToUpper("hello fasiha")

	// Print labeled outputs alongside variable values
	fmt.Println("Square:", result)
	fmt.Println("InUpper:", upper)

	// Check if "love" is inside "I love Go" and print the boolean result
	fmt.Println(strings.Contains("I love Go", "love"))

	// Print the current local date and time
	fmt.Println(time.Now())

	// Call exported functions from our custom packages
	src.Something()
	calculator.Add(5, 6)

	// Call Square(), save the returned integer in 'answer'
	answer := calculator.Square(6)

	// Print the square result
	fmt.Println("Square:", answer)

	notification.Notify()
}
// In Go, a name starting with a capital letter is exported (accessible from other packages).
// A name starting with a lowercase letter is unexported (accessible only within its package).
// go build - Compiles the Go program and creates an executable file.
