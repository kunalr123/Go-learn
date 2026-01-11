package main

import "fmt"

func main() {
	// pointers
	// sometimes while passing variables, copy has passed and it create a irregularity that why we pass memory address using pointers

	// var ptr *int
	// fmt.Println("value of ptr :",ptr) //nil output

	myNum := 23

	var ptr = &myNum    //& means reference 
	fmt.Println("value of ptr :",ptr)   //-address
	fmt.Println("value of ptr :",*ptr)  // value
	fmt.Println("value of ptr :",&ptr) //addrress ka address
   
	*ptr = *ptr + 2
	fmt.Println("new value",myNum)

	// ptr = &myNum + 2    pointer arithmatic is not allowed in c++ allowed






}