package main

import (
	"bufio"
	"fmt"
	"os"
)

func main()  {
	welcome:= "Welcome to user input handling in Go!"
	fmt.Println(welcome)

	reader:=bufio.NewReader(os.Stdin)
	fmt.Println("Enter your name: ")
	input,_:=reader.ReadString('\n')
	fmt.Println("Name is: ", input)
	fmt.Printf("Type of this rating is %T", input)
	
}