package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	fmt.Println("Hello, World!")
	content:= "This is a sample content for file operations in Go."
	file, err := os.Create("./myfile.txt")
	if err != nil {
		panic(err)
	}
	length, err := io.WriteString(file, content)
	if err != nil {
		panic(err)
	}
	fmt.Println("Length is", length)
	defer file.Close()
	readFile("./myfile.txt")
}

func readFile(filename string){
	dataBytes,err:= ioutil.ReadFile(filename)
	checkNilError(err)
	fmt.Println("File content is:", string(dataBytes))

}

func checkNilError(err error){
	if err != nil {
		panic(err)
	}	
}