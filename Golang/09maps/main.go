package main

import (
	"fmt"
	// "map"
)

func main() {
	//  maps

	languages := make(map[string]string)
	languages["js"] = "javascript"
	languages["Go"] = "Golang"
	languages["Py"] = "Python"


	fmt.Println("list of all language:",languages)
	fmt.Println("js shorts",languages["js"])

	delete(languages,"Py")
	fmt.Println("list of all language:",languages)

	for key, value := range languages{
		fmt.Printf("for key %v,value is %v\n",key,value)
	}





}