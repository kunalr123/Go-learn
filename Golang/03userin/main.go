package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// fmt.Println("heelo this is me ")

	reader := bufio.NewReader(os.Stdin)  //i/o is getting from os library
	fmt.Println("Enter the raring :")

	//comma ok //err ok syntax

	// input, err   we can use _
	input, _ := reader.ReadString('\n')
	fmt.Println("thanks ratig", input)
	fmt.Printf("type is %T", input)

}
