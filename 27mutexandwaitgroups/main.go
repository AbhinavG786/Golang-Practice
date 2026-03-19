package main

import (
	"fmt"
	"sync"
)


func main() {
	fmt.Println("Race conditions")
wg:=&sync.WaitGroup{}
mut:=&sync.RWMutex{}


var score=[]int{0}

wg.Add(4)
	go func(wg *sync.WaitGroup,m *sync.RWMutex){
		fmt.Println("1st goroutine")
		m.Lock()
		score=append(score,1)
		m.Unlock()
		defer wg.Done()
	}(wg,mut)
	go func(wg *sync.WaitGroup,m *sync.RWMutex){
		fmt.Println("2nd goroutine")
		m.Lock()
		score=append(score,2)
		m.Unlock()
		defer wg.Done()
	}(wg,mut)
	go func(wg *sync.WaitGroup, m *sync.RWMutex){
		fmt.Println("3rd goroutine")
		m.Lock()
		score=append(score,3)
		m.Unlock()
		defer wg.Done()
	}(wg,mut)
	go func(wg *sync.WaitGroup, m *sync.RWMutex){
		fmt.Println("4th goroutine")
		m.RLock()
		fmt.Println("Current Score:",score)
		m.RUnlock()
		defer wg.Done()
	}(wg,mut)

	wg.Wait()
	// fmt.Println("Score:",score)
}

