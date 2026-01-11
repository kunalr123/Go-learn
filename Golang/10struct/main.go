package main

import "fmt"

func main(){


	kunal := User{"kunal","kunal@gmail.com",true,21}
	fmt.Println(kunal)
	fmt.Printf("kunal is : %+v\n",kunal)
	kunal.Getstatus()
	kunal.getmail()
	


}

type User struct{
	name string
	email string
	status bool 
	age int
}


// methods 


func (u User) Getstatus(){
	fmt.Println("is  active",u.status)
}

func (u User) getmail(){
	u.email = "kunal@siemens.com"
	fmt.Println("ne email",u.email)


}