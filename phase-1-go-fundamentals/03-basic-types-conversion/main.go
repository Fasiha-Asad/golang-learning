package main
import "fmt"
func main() {

	// int stores positive, negative, and zero whole numbers.
	var age int=20
	var temperature int= -5
	var marks int=15

	fmt.Println("Age:",age)
	fmt.Println("Temperature:",temperature)
	fmt.Println("Marks:",marks)

    // uint stores only zero and positive whole numbers.
	var students uint = 50
	var books uint= 0

	fmt.Println("Students:",students)
	fmt.Println("Books:",books)

    // float32 stores decimal numbers.
	var price float32= 67.8

	// float64 also stores decimal numbers with more precision.
	var percentage float64= 56.5

	fmt.Println("Price:",price)
	fmt.Println("Percentage",percentage)


}
