package main
import "fmt"

func main()  {
	fmt.Println("Hello, World!")

	var fruitList [4]string
	fruitList[0] = "Apple"
	fruitList[1] = "Banana"
	fruitList[3] = "Mango"

	fmt.Println("Fruit List:", fruitList)
	fmt.Println("Length of Fruit List:", len(fruitList))

	var vegList = [3]string{"Carrot", "Potato", "Cabbage"}
	fmt.Println("Vegetable List:", vegList)
}