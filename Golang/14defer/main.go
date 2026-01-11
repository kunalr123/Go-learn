package main

import "fmt"

func main() {

	
	defer fmt.Println("world")   // 4nd
	defer fmt.Println("world 2")  // 3st
	fmt.Println("Hello")   //1
	mydiff()  //2
}

// last in first out   =---- queue is created  
// 3210 opt
func mydiff(){
	for i := 0; i < 4; i++ {
		defer fmt.Println(i)
		
	}
}