package main

import "fmt"

func main() {
	fmt.Println("Structs")
	//no inheritance in golang, no super keyword

	abhinav:=User{"Abhinav", "abhinav@example.com", true, 30}
	fmt.Println("User details are:", abhinav)

	fmt.Printf("User details are: %+v\n", abhinav)
	fmt.Println("User name is:", abhinav.Name)
	status:= abhinav.GetStatus()
	fmt.Println("User status is:", status)
	abhinav.NewMail()
	fmt.Println("User email is:", abhinav.Email)
}

type User struct {
	Name  string
	Email string
	Status bool
	Age    int
}

func (u User) GetStatus() string {
	if u.Status {
		return "Active"
	}
	return "Inactive"
}

func(u User) NewMail(){
	u.Email="test@go"
	fmt.Println("New email is:", u.Email)
}