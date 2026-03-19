package main
import "fmt"
func main() {
	fmt.Println("Hello, World!")

	days:=[]string{"Sunday","Monday","Tuesday","Wednesday","Thursday","Friday","Saturday"}
	fmt.Println("Days are:",days)

	// for d:=0;d<len(days);d++{
	// 	fmt.Println(days[d])
	// }

	// for i:=range days{
	// 	fmt.Println(days[i])
	// }

	// for index,day:=range days{
	// 	fmt.Printf("Index is %v and day is %v\n",index,day)
	// }

	rogueValue:=1
	for rogueValue<10{
		if rogueValue==2{
			goto lco
		}
		if rogueValue==5{
			break
		} else if rogueValue==3{
			rogueValue++
			continue
		}
		fmt.Println("Rogue value is:",rogueValue)
		rogueValue++
	}

	lco: fmt.Println("Learning Code with Abhinav")


}