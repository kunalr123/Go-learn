package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// if else

	loginacc := 23
	var result string


	if loginacc == 30 {
		result = "number is that "
	}else if loginacc > 12 {
		result = "smaller "
	}else{
		result = "not taht num"
	}
	
	fmt.Println(result)


	if num := 3; num <10{
		fmt.Println("Num is leass ")
	}else{
		fmt.Println("num is not ")
	}




	//switch case 

	rand.Seed(time.Now().UnixNano())
	diceno := rand.Intn(6)+1 

	switch diceno{
	case 1:
		fmt.Println("1 in on ")

	case 2: 
	fmt.Print("2 is on")
	case 3: 
	fmt.Print("3 is on")
	case 4: 
	fmt.Print("4 is on")
	case 5: 
	fmt.Print("5 is on")
	case 6: 
	fmt.Print("6 is on")
	default:
		fmt.Println("No number")

	}




}