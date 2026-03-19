package main

import (
	"fmt"
	"sort"
)


func main()  {
	fmt.Println("Hello, World!")

var fruitList=[]string{"Apple","Mango","Banana","Peach"}
fmt.Printf("Type of fruitlist is %T\n",fruitList)

fruitList=append(fruitList, "Cherry","Tomato")
fmt.Println(fruitList)

fruitList=append(fruitList[:3])
fmt.Println(fruitList)

highScores:=make([]int,4)
highScores[0]=300
highScores[1]=200
highScores[2]=400
highScores[3]=100

highScores=append(highScores, 500, 600, 700)

sort.Ints(highScores)
fmt.Println(highScores)
fmt.Println("Length of highScores is:",len(highScores))
fmt.Println("Capacity of highScores is:",cap(highScores))
fmt.Println(sort.IntsAreSorted(highScores))

var courses=[]string{"ReactJS","NodeJS","JavaScript","Ruby","Python","PHP"}
fmt.Println(courses)
var index int=2
courses=append(courses[:index],courses[index+1:]...)
fmt.Println(courses)
}
