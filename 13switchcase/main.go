package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("Hello, World!")
	diceNumber:=rand.Intn(6)+1
	fmt.Println("Dice number is:",diceNumber)

	switch diceNumber {
	case 1: fmt.Println("You got 1, you can open")
	case 2: fmt.Println("You got 2, you can move 2 steps")
	case 3: 
	fmt.Println("You got 3, you can move 3 steps")
	fallthrough
	case 4: 
	fmt.Println("You got 4, you can move 4 steps")
	fallthrough
	case 5: fmt.Println("You got 5, you can move 5 steps")
	case 6: fmt.Println("You got 6, you can move 6 steps and roll the dice again")
	default: fmt.Println("Invalid Dice number")
	}

}