
// An executable Go program uses 'package main' (must be lowercase).
package main

// Import the 'fmt' package to print output to the terminal.
import "fmt"

// main() is the entry point where the program starts running.
func main() {

	// Declare variables explicitly using 'var' with the int data type.
	var age int = 20
	var marks int = 40

	// Update the value of an existing variable using '='.
	marks = 67

	// Print the values of age (20) and marks (67).
	fmt.Println(age)
	fmt.Println(marks)

	// Declare and initialize a string variable using short declaration (:=).
	// Go automatically detects the variable's type from the assigned value.
	name := "Fasiha"
	fmt.Println(name)

	// Declare a boolean variable using short declaration.
	// A boolean variable stores either true or false.
	isAdmin := true
	fmt.Println(isAdmin)

	// Print formatted text using Printf.
	// %s is a placeholder for a string, and \n moves the cursor to a new line.
	nam := "Fasiha"
	fmt.Printf("Name: %s\n", nam)

	// %T displays the data type of a variable.
	num := 5
	fmt.Printf("Type: %T\n", num)

	// Zero values: variables declared without an initial value get default values.
	// int -> 0, string -> "" (empty string), bool -> false.
	var agge int
	var namme string
	var isStudent bool

	fmt.Println(agge)      // Prints 0.
	fmt.Println(namme)     // Prints an empty line.
	fmt.Println(isStudent) // Prints false.

	// Update the value of an existing variable using '='.
	// Using := with an already declared variable alone causes a compilation error.
	n := 34
	n = 23
	fmt.Println(n) // Prints 23.

	// Declare a constant using 'const'.
	// A constant's value cannot be changed after declaration.
	const uni = "Szabist"
	fmt.Println(uni)

	// Declare multiple related constants inside a constant block.
	const (
		university = "Szabist"
		city       = "Islamabad"
		year       = 2026
	)

	fmt.Println(university)
	fmt.Println(city)
	fmt.Println(year)

	// iota automatically generates increasing integer values starting from 0.
	const (
		red   = iota // 0
		green         // 1
		blue          // 2
		pink          // 3
	)

	// Printing constants in a different order does not change their assigned values.
	fmt.Println(red)   // Prints 0.
	fmt.Println(pink)  // Prints 3.
	fmt.Println(blue)  // Prints 2.
	fmt.Println(green) // Prints 1.

	// iota starts again from 0 in each new constant block.
	const (
		a = iota // 0
		b        // 1
		c        // 2
	)

	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)
}