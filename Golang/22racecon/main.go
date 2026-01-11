package main

import (
	"fmt"
	"sync"
	"time"
)

var counter = 0
var mu sync.Mutex

func increment() {
	mu.Lock()
	counter++
	mu.Unlock()
}

func main() {
	for i := 0; i < 1000; i++ {
		go increment()
	}

	time.Sleep(1 * time.Second)
	fmt.Println("Final Counter:", counter)
}
