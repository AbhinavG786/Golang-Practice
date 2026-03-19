package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt	.Println("Channels in Go")
	myCh:=make(chan int,2)
	wg:=&sync.WaitGroup{}
	
	// myCh<-42
	// fmt.Println(<-myCh)
wg.Add(2)
	//Receive Only
	go func(ch chan<- int,wg *sync.WaitGroup){
		ch<-42
		ch<-5
		close(myCh)
		wg.Done()
	}(myCh,wg)

	//Send Only
	go func(ch <-chan int,wg *sync.WaitGroup){
		val,isChannelOpen:= <-ch
		fmt.Println(val,isChannelOpen)

		fmt.Println(<-ch)
		wg.Done()
	}(myCh,wg)

	wg.Wait()
}