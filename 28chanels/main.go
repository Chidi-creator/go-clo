package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Chanels in  golang")

	myCh := make(chan int)
	wg := &sync.WaitGroup{}

	// myCh <- 5

	// fmt.Println(<-myCh)
	wg.Add(2)
	go func(ch chan int, wg *sync.WaitGroup) {

		wg.Done()
	}(myCh, wg)
	go func(ch chan int, wg *sync.WaitGroup) {

		wg.Done()

	}(myCh, wg)
}
