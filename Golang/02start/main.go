package main

import "fmt"

//  jwtToken :=  30000  //cant do 

 const LoginToken string = "shbfnfbdb"  //public because of L is capital starting 



func main(){
	var username string = "Kunal"
	fmt.Println(username)
	fmt.Printf("variable of type: %T\n",username)

	var IsloggedIn bool = false 
	fmt.Println(IsloggedIn)
	fmt.Printf("variable of type: %T \n",IsloggedIn)

	var luckyNo uint8 = 255
	fmt.Println(luckyNo)
	fmt.Printf("variable of type: %T \n",luckyNo)

	var luckyfloat float32 = 255.777677677
	fmt.Println(luckyfloat)
	fmt.Printf("variable of type: %T \n",luckyfloat)

	// default values and some aliases


	var anotherVatiable int 
	fmt.Println(anotherVatiable)
	fmt.Printf("variable of type: %T \n",anotherVatiable)

	// implicit 

	var website = "myweb.in"
	fmt.Println(website)

	// no var 

	NumberUUser := 300000
	fmt.Println(NumberUUser)

	fmt.Println(LoginToken)
	fmt.Printf("variable of type: %T \n",LoginToken)


}