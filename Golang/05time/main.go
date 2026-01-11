package main

import ("fmt"
    "time" )

func main() {
	fmt.Println("Welcome to time")


	presentime := time.Now()
	fmt.Println(presentime)

	fmt.Println(presentime.Format("01-02-2006 15:04:05  Monday "))  //must be in this formate and ssame value not other valuses
     
	createdate := time.Date(2025,time.February,13,12,0,0,0,time.UTC)
    day := createdate.Day()

	fmt.Printf("day = %v",day)
	fmt.Println(createdate)
}
