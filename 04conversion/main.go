package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main()  {
	reader:=bufio.NewReader(os.Stdin)
	input,_:=reader.ReadString('\n')
	fmt.Println("You entered: ", input)

	numRating,err:=strconv.ParseFloat(strings.TrimSpace(input),64)

	if err!=nil{
		fmt.Println("Error occurred while converting string to float64", err)
	}	else{
		fmt.Println("Added 1 to your rating: ", numRating+1)
	}
}