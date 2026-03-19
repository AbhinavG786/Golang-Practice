package main
import "fmt"

func main()  {
	fmt.Println("Hello, World!")

	var ptr *int
	fmt.Println("Value of ptr:", ptr)

	myNumber := 42
	ptr = &myNumber
	fmt.Println("Address of myNumber:", ptr)
	fmt.Println("Value at ptr:", *ptr)

	*ptr=*ptr *2
	fmt.Println("New value of myNumber:", myNumber)
}