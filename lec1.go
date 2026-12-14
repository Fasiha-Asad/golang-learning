
package main

// Import built-in packages and our own custom folders/packages
import (
	"fmt"
	"math"
	"strings"
	"time"
	"golang/src"        // Our custom 'src' package (its init() runs FIRST before main's init())
	"golang/calculator" // Our custom 'calculator' package
)

// main() is where the program starts running (runs AFTER all init() functions finish)
func main() {
	// Print simple text messages on the screen
	fmt.Println("I am learning go")
	fmt.Println("This is my first language journey")

	// Find the square root of 25 (answer is 5) and store it in 'result'
	result := math.Sqrt(25)

	// Change all letters to CAPITAL letters
	Upper := strings.ToUpper("hello fasiha")

	// Print the results
	fmt.Println("Square:", result)
	fmt.Println("InUpper:", Upper)

	// Check if the word "love" is inside "I love Go" (prints true)
	fmt.Println(strings.Contains("I love Go", "love"))

	// Print the current date and time
	fmt.Println(time.Now())

	// Call the Something() function from our 'src' package
	src.Something()

	// Call the Add() function from our 'calculator' package
	calculator.Add(5, 6)

	// Call the Square() function, save the returned answer, and print it
	answer := calculator.Square(6)
	fmt.Println("Square:", answer)


	var age int = 20
	var marks int = 40
	marks=67
	fmt.Println(age)
	fmt.Println(marks)

	name:="Fasiha"
	fmt.Println(name)

	isAdmin:=true
	fmt.Println(isAdmin)

	nam:="Fasiha"
	fmt.Printf("Name: %s",nam)

	num:=5
	fmt.Printf("Name: %T",num)

	var agge int
    var namme string
    var isStudent bool 
    fmt.Println(agge)
	fmt.Println(namme)
	fmt.Println(isStudent)

	n:=34
	n=23
	fmt.Println(n)

	const uni="Szabist"
	fmt.Println(uni)

	const(
		university="Szabist" 
		city="Islamabad"
		year=2026
	)
	fmt.Println(university)
	fmt.Println(city)
	fmt.Println(year)

	const(
		red=iota
		green
		blue
		pink
	)

	fmt.Println(red)
	fmt.Println(pink)
	fmt.Println(blue)
	fmt.Println(green)


	const(
		a=iota
		b
		c
	)

	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)

}


// init() is a special function that runs automatically BEFORE main() for setup work.
// Order: Imported package init() (src) runs FIRST -> main's init() runs SECOND -> main() runs LAST.
func init() {
	fmt.Println("Shop is ready")
}