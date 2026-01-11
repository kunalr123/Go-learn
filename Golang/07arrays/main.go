package main

import "fmt"

// Arrays have fixed size. Slices are dynamic and flexible.

func main(){
	// arrays 

	var listone [3]string
	listone[0] = "Ram"
	listone[1] = " Sita"
	listone[2] = "laxman"


	fmt.Println(listone)

	var listtwo = [7]string{"narada","laxmi","brahma"}

	fmt.Println(listtwo)
	fmt.Println(len(listtwo))
}