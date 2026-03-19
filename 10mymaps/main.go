package main

import "fmt"

func main() {
	fmt.Println("Maps")

	languages:=make(map[string]string)
	languages["JS"]="JavaScript"
	languages["RB"]="Ruby"
	languages["PY"]="Python"
	fmt.Println("List of languages:",languages)
	fmt.Println("Js shorts for ",languages["JS"])

	delete(languages,"RB")
	fmt.Println("List of languages:",languages)

	for key,value:=range languages{
		fmt.Printf("For key %v, value is %v\n",key,value)
	}
}