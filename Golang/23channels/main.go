package main

import (
	"fmt"
	"sync"
)

func main(){
	fmt.Println("CHANNELS IN GO ")

	mychn := make(chan int,1)
	wg := &sync.WaitGroup{}

	// mychn <- 5  //push value 
	// fmt.Println(<-mychn) //listen value 
                 // deadlock
    wg.Add(2)
	go func(ch chan int,wg *sync.WaitGroup){
	val,ischannelopen := <- mychn

	fmt.Println(ischannelopen)
	fmt.Println(val)
     fmt.Println(<-mychn)
    //  fmt.Println(<-mychn)
		wg.Done()
	}(mychn,wg)
	go func(ch chan int,wg *sync.WaitGroup){
		mychn <- 5
		mychn <- 7
		close(mychn)  //listening is aloow 0 give on closed channel
		wg.Done()
	}(mychn,wg)

   wg.Wait()
}