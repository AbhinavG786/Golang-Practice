package main

import "fmt"

func main() {
	fmt.Println("Structs")
	//no inheritance in golang, no super keyword

	abhinav:=User{"Abhinav", "abhinav@example.com", true, 30}
	fmt.Println("User details are:", abhinav)

	fmt.Printf("User details are: %+v\n", abhinav)
	fmt.Println("User name is:", abhinav.Name)
}

type User struct {
	Name  string
	Email string
	Status bool
	Age    int
}