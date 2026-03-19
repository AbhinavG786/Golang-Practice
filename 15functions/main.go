package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	greeter()
	result := add(3, 4)
	fmt.Println("Sum of 3 and 4 is:", result)

	total, msg := proAdder(1, 2, 3, 4, 5)
	fmt.Println("Sum of multiple values is:", total)
	fmt.Println("Message from proAdder:", msg)
}

func greeter(){
	fmt.Println("Namaste from greeter function")
}

func add (a int,b int) int{
	return a + b
}

func proAdder(values ...int) (int,string) {
	sum := 0
	for _,v:=range values{
		sum += v
	}
	return sum,"Addition Complete"
}