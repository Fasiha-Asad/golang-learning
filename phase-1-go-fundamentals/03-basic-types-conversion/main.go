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
    
	// bool stores only true or false values.
	var isStudent bool = true
	var isAdmin bool= false
	fmt.Println("Is Student:",isStudent)
	fmt.Println("Is Admin:",isAdmin)
    
	// string stores text values.
	var name string = "Fasiha"
	var city string= "Islamabad"
	fmt.Println("Name:",name)
	fmt.Println("City:",city)

	var letter byte = 'D'
	fmt.Println(letter)

    letterr := byte('A')
	fmt.Println(letterr)

	var l rune = 'ع'
	fmt.Println(l)
	fmt.Println(string(l))

	var number int=10
	var decimal float64 = float64(number)
	fmt.Println(number)
	fmt.Println(decimal)

	fmt.Printf("%T\n",number)
	fmt.Printf("%T\n",decimal)



}
