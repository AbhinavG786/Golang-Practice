package main

import "fmt"

func main() {
	defer fmt.Println("This is deferred and will run last.")
	defer fmt.Println("This is also deferred and will run second.")
	defer fmt.Println("This is the first deferred statement and will run first.")
	fmt.Println("Hello, World!")
	myDefer()
}

func myDefer(){
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)	
	}
}