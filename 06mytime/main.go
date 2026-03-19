package main

import (
	"fmt"
	"time"
)

func main()  {
	fmt.Println("My Time Package")
	presentTime:=time.Now()
	fmt.Println("Present time is: ", presentTime)
	fmt.Println(presentTime.Format("01-02-2006 15:04:05 Monday"))

	createdDate:=time.Date(2020, time.January,10,21,57,0,0,time.UTC)
	fmt.Println("Created date is: ", createdDate)
	fmt.Println("Created date formatted is: ", createdDate.Format("01-02-2006 Monday"))
}