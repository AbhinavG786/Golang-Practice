package main

import (
	"fmt"
)

const LoginToken string= "qwertyuiop" //Public variable due to first letter capital

func main()  {
	var username string = "Abhinav"
	fmt.Println(username)
	fmt.Printf("Variable is of type: %T \n",username)

	var isLoggedIn bool
	fmt.Println(isLoggedIn)
	fmt.Printf("Variable is of type: %T \n",isLoggedIn)

	var smallVal uint8 = 255
	fmt.Println(smallVal)
	fmt.Printf("Variable is of type: %T \n",smallVal)

	var smallFloat float32
	fmt.Printf("Variable is of type: %T \n",smallFloat)

	var anotherVariable int
	fmt.Println(anotherVariable)
	fmt.Printf("Variable is of type: %T \n",anotherVariable)

	var website = "jssabhinav.github.io"
	fmt.Println(website)

	numberofUsers := 3000
	fmt.Println(numberofUsers)
	fmt.Printf("Variable is of type: %T \n",numberofUsers)
	
	fmt.Println("Login Token is: ",LoginToken)
	fmt.Printf("Variable is of type: %T \n",LoginToken)
}