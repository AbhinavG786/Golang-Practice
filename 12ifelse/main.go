package main
import "fmt"

func main() {
	fmt.Println("Hello, World!")

	loginCount := 10
	var result string
	if loginCount<5 {
		result="Regular User"
	} else if loginCount>=10 && loginCount<15 {
		result="Loyal User"
	}	 else {
		result="Premium User"
	}

	fmt.Println("Result is:", result)

	if num:=3;num<10{
		fmt.Println("Num is less than 10")
	} else{
		fmt.Println("Num is greater than 10")
	}
}